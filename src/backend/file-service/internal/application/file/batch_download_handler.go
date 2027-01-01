package file

import (
	"archive/zip"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"file-service/internal/domain/models"
	"file-service/internal/domain/repository"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"
)

type BatchStorage interface {
	GetObject(ctx context.Context, key string) (io.ReadCloser, error)
	PutObject(ctx context.Context, key string, reader io.Reader, size int64, contentType string) error
	PresignDownload(ctx context.Context, key string, ttl time.Duration) (string, error)
	Stat(ctx context.Context, key string) (*models.ObjectInfo, error)
}

type BatchDownloadHandler struct {
	fileRepository repository.FileRepository
	storage        BatchStorage
	downloadURLTTL time.Duration
}

func NewBatchDownloadHandler(
	fileRepository repository.FileRepository,
	storage BatchStorage,
	downloadURLTTL time.Duration,
) *BatchDownloadHandler {
	return &BatchDownloadHandler{
		fileRepository: fileRepository,
		storage:        storage,
		downloadURLTTL: downloadURLTTL,
	}
}

type BatchDownloadCommand struct {
	FileIDs []string
	OwnerID string
}

type BatchDownloadStartResult struct {
	JobID string
}

type BatchDownloadStatusResult struct {
	Status string
	URL    string
}

type batchZipEntry struct {
	name       string
	storageKey string
}

func (h *BatchDownloadHandler) Start(ctx context.Context, cmd BatchDownloadCommand) (*BatchDownloadStartResult, error) {
	ownerID := strings.TrimSpace(cmd.OwnerID)
	if ownerID == "" {
		return nil, models.ErrInvalidFileOwner
	}
	if len(cmd.FileIDs) == 0 {
		return nil, models.ErrInvalidFileID
	}

	entries := make([]batchZipEntry, 0, len(cmd.FileIDs))
	for _, rawID := range cmd.FileIDs {
		fileID := strings.TrimSpace(rawID)
		if fileID == "" {
			return nil, models.ErrInvalidFileID
		}
		meta, err := h.fileRepository.GetByID(ctx, fileID)
		if errors.Is(err, models.ErrResourceNotFound) {
			return nil, models.ErrResourceNotFound
		}
		if err != nil {
			return nil, fmt.Errorf("get file metadata: %w", err)
		}
		if meta == nil || meta.OwnerID != ownerID {
			return nil, models.ErrResourceNotFound
		}
		entries = append(entries, batchZipEntry{name: meta.Name, storageKey: meta.StorageKey})
	}

	idBytes := make([]byte, 16)
	if _, err := rand.Read(idBytes); err != nil {
		return nil, fmt.Errorf("generate job ID: %w", err)
	}
	jobID := hex.EncodeToString(idBytes)
	zipKey := fmt.Sprintf("%s/zip/%s.zip", ownerID, jobID)

	go h.generateZip(context.Background(), entries, zipKey)

	return &BatchDownloadStartResult{JobID: jobID}, nil
}

func (h *BatchDownloadHandler) generateZip(ctx context.Context, entries []batchZipEntry, zipKey string) {
	pr, pw := io.Pipe()
	zipErrCh := make(chan error, 1)

	go func() {
		defer pw.Close()
		zw := zip.NewWriter(pw)
		for _, entry := range entries {
			rc, err := h.storage.GetObject(ctx, entry.storageKey)
			if err != nil {
				zipErrCh <- fmt.Errorf("get object %q: %w", entry.storageKey, err)
				return
			}
			w, err := zw.Create(entry.name)
			if err != nil {
				rc.Close()
				zipErrCh <- fmt.Errorf("create zip entry %q: %w", entry.name, err)
				return
			}
			if _, err := io.Copy(w, rc); err != nil {
				rc.Close()
				zipErrCh <- fmt.Errorf("copy %q: %w", entry.name, err)
				return
			}
			rc.Close()
		}
		if err := zw.Close(); err != nil {
			zipErrCh <- fmt.Errorf("close zip: %w", err)
			return
		}
		zipErrCh <- nil
	}()

	putErr := h.storage.PutObject(ctx, zipKey, pr, -1, "application/zip")
	pr.Close()

	zipErr := <-zipErrCh
	if putErr != nil {
		slog.Error("batch zip upload failed", "key", zipKey, "error", putErr)
		return
	}
	if zipErr != nil {
		slog.Error("batch zip generation failed", "key", zipKey, "error", zipErr)
	}
}

func (h *BatchDownloadHandler) GetStatus(ctx context.Context, jobID, ownerID string) (*BatchDownloadStatusResult, error) {
	jobID = strings.TrimSpace(jobID)
	ownerID = strings.TrimSpace(ownerID)
	if jobID == "" || ownerID == "" {
		return nil, models.ErrInvalidFileID
	}

	zipKey := fmt.Sprintf("%s/zip/%s.zip", ownerID, jobID)

	_, err := h.storage.Stat(ctx, zipKey)
	if errors.Is(err, models.ErrObjectNotFound) {
		return &BatchDownloadStatusResult{Status: "processing"}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("stat zip: %w", err)
	}

	url, err := h.storage.PresignDownload(ctx, zipKey, h.downloadURLTTL)
	if err != nil {
		return nil, err
	}

	return &BatchDownloadStatusResult{
		Status: "completed",
		URL:    url,
	}, nil
}
