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
	fileRepository   repository.FileRepository
	folderRepository repository.FolderRepository
	storage          BatchStorage
	downloadURLTTL   time.Duration
}

func NewBatchDownloadHandler(
	fileRepository repository.FileRepository,
	folderRepository repository.FolderRepository,
	storage BatchStorage,
	downloadURLTTL time.Duration,
) *BatchDownloadHandler {
	return &BatchDownloadHandler{
		fileRepository:   fileRepository,
		folderRepository: folderRepository,
		storage:          storage,
		downloadURLTTL:   downloadURLTTL,
	}
}

type BatchDownloadCommand struct {
	FileIDs   []string
	FolderIDs []string
	OwnerID   string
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

func (h *BatchDownloadHandler) collectFolderEntries(
	ctx context.Context,
	folderID, ownerID, prefix string,
	entries *[]batchZipEntry,
) error {
	folder, err := h.folderRepository.GetByID(ctx, folderID)
	if errors.Is(err, models.ErrResourceNotFound) {
		return models.ErrResourceNotFound
	}
	if err != nil {
		return fmt.Errorf("get folder: %w", err)
	}
	if folder == nil || folder.OwnerID != ownerID {
		return models.ErrResourceNotFound
	}

	folderPath := folder.Name
	if prefix != "" {
		folderPath = prefix + "/" + folder.Name
	}

	files, err := h.fileRepository.ListByParentID(ctx, folderID, ownerID)
	if err != nil {
		return fmt.Errorf("list files: %w", err)
	}
	for _, f := range files {
		*entries = append(*entries, batchZipEntry{
			name:       folderPath + "/" + f.Name,
			storageKey: f.StorageKey,
		})
	}

	subfolders, err := h.folderRepository.ListByParentID(ctx, folderID, ownerID)
	if err != nil {
		return fmt.Errorf("list subfolders: %w", err)
	}
	for _, sf := range subfolders {
		if err := h.collectFolderEntries(ctx, sf.ID, ownerID, folderPath, entries); err != nil {
			return err
		}
	}

	return nil
}

func (h *BatchDownloadHandler) Start(ctx context.Context, cmd BatchDownloadCommand) (*BatchDownloadStartResult, error) {
	ownerID := strings.TrimSpace(cmd.OwnerID)
	if ownerID == "" {
		return nil, models.ErrInvalidFileOwner
	}

	entries := make([]batchZipEntry, 0, len(cmd.FileIDs)+len(cmd.FolderIDs))

	for _, rawID := range cmd.FileIDs {
		fileID := strings.TrimSpace(rawID)
		if fileID == "" {
			continue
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

	for _, rawID := range cmd.FolderIDs {
		folderID := strings.TrimSpace(rawID)
		if folderID == "" {
			continue
		}
		if err := h.collectFolderEntries(ctx, folderID, ownerID, "", &entries); err != nil {
			return nil, err
		}
	}

	if len(entries) == 0 {
		return nil, models.ErrInvalidFileID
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
	slog.Info("generateZip started", "key", zipKey, "entries", len(entries))

	ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()

	pr, pw := io.Pipe()
	zipErrCh := make(chan error, 1)

	go func() {
		defer pw.Close()
		zw := zip.NewWriter(pw)
		for i, entry := range entries {
			slog.Info("generateZip: fetching file", "key", zipKey, "index", i, "name", entry.name)
			rc, err := h.storage.GetObject(ctx, entry.storageKey)
			if err != nil {
				slog.Error("generateZip: GetObject failed", "key", zipKey, "storageKey", entry.storageKey, "error", err)
				zipErrCh <- fmt.Errorf("get object %q: %w", entry.storageKey, err)
				return
			}
			w, err := zw.Create(entry.name)
			if err != nil {
				rc.Close()
				slog.Error("generateZip: zw.Create failed", "key", zipKey, "name", entry.name, "error", err)
				zipErrCh <- fmt.Errorf("create zip entry %q: %w", entry.name, err)
				return
			}
			n, err := io.Copy(w, rc)
			rc.Close()
			if err != nil {
				slog.Error("generateZip: io.Copy failed", "key", zipKey, "name", entry.name, "error", err)
				zipErrCh <- fmt.Errorf("copy %q: %w", entry.name, err)
				return
			}
			slog.Info("generateZip: file added", "key", zipKey, "name", entry.name, "bytes", n)
		}
		if err := zw.Close(); err != nil {
			slog.Error("generateZip: zw.Close failed", "key", zipKey, "error", err)
			zipErrCh <- fmt.Errorf("close zip: %w", err)
			return
		}
		slog.Info("generateZip: ZIP writer finished", "key", zipKey)
		zipErrCh <- nil
	}()

	slog.Info("generateZip: calling PutObject", "key", zipKey)
	putErr := h.storage.PutObject(ctx, zipKey, pr, -1, "application/zip")
	pr.Close()
	slog.Info("generateZip: PutObject returned", "key", zipKey, "error", putErr)

	zipErr := <-zipErrCh
	if putErr != nil {
		slog.Error("batch zip upload failed", "key", zipKey, "error", putErr)
		return
	}
	if zipErr != nil {
		slog.Error("batch zip generation failed", "key", zipKey, "error", zipErr)
		return
	}
	slog.Info("generateZip: completed successfully", "key", zipKey)
}

func (h *BatchDownloadHandler) GetStatus(ctx context.Context, jobID, ownerID string) (*BatchDownloadStatusResult, error) {
	jobID = strings.TrimSpace(jobID)
	ownerID = strings.TrimSpace(ownerID)
	if jobID == "" || ownerID == "" {
		return nil, models.ErrInvalidFileID
	}

	zipKey := fmt.Sprintf("%s/zip/%s.zip", ownerID, jobID)
	slog.Info("GetStatus: checking zip", "zipKey", zipKey)

	_, err := h.storage.Stat(ctx, zipKey)
	if errors.Is(err, models.ErrObjectNotFound) {
		slog.Info("GetStatus: zip not found yet", "zipKey", zipKey)
		return &BatchDownloadStatusResult{Status: "processing"}, nil
	}
	if err != nil {
		slog.Error("GetStatus: stat failed", "zipKey", zipKey, "error", err)
		return nil, fmt.Errorf("stat zip: %w", err)
	}
	slog.Info("GetStatus: zip found", "zipKey", zipKey)

	url, err := h.storage.PresignDownload(ctx, zipKey, h.downloadURLTTL)
	if err != nil {
		return nil, err
	}

	return &BatchDownloadStatusResult{
		Status: "completed",
		URL:    url,
	}, nil
}
