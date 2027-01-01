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
	"strings"
	"time"
)

type BatchStorage interface {
	GetObject(ctx context.Context, key string) (io.ReadCloser, error)
	PutObject(ctx context.Context, key string, reader io.Reader, size int64, contentType string) error
	PresignDownload(ctx context.Context, key string, ttl time.Duration) (string, error)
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

type BatchDownloadResult struct {
	URL       string
	ExpiresAt time.Time
}

func (h *BatchDownloadHandler) Handle(ctx context.Context, cmd BatchDownloadCommand) (*BatchDownloadResult, error) {
	ownerID := strings.TrimSpace(cmd.OwnerID)
	if ownerID == "" {
		return nil, models.ErrInvalidFileOwner
	}
	if len(cmd.FileIDs) == 0 {
		return nil, models.ErrInvalidFileID
	}

	type zipEntry struct {
		name       string
		storageKey string
	}
	entries := make([]zipEntry, 0, len(cmd.FileIDs))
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
		entries = append(entries, zipEntry{name: meta.Name, storageKey: meta.StorageKey})
	}

	idBytes := make([]byte, 16)
	if _, err := rand.Read(idBytes); err != nil {
		return nil, fmt.Errorf("generate zip ID: %w", err)
	}
	zipKey := fmt.Sprintf("%s/zip/%s.zip", ownerID, hex.EncodeToString(idBytes))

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
		return nil, fmt.Errorf("upload zip: %w", putErr)
	}
	if zipErr != nil {
		return nil, fmt.Errorf("generate zip: %w", zipErr)
	}

	url, err := h.storage.PresignDownload(ctx, zipKey, h.downloadURLTTL)
	if err != nil {
		return nil, err
	}

	return &BatchDownloadResult{
		URL:       url,
		ExpiresAt: time.Now().UTC().Add(h.downloadURLTTL),
	}, nil
}
