package file

import (
	"context"
	"errors"
	"file-service/internal/domain/models"
	"file-service/internal/domain/repository"
	"fmt"
	"strings"
	"time"
)

type DownloadSigner interface {
	PresignDownload(ctx context.Context, key string, ttl time.Duration) (string, error)
}

type DownloadHandler struct {
	fileRepository repository.FileRepository
	signer         DownloadSigner
	downloadURLTTL time.Duration
}

func NewDownloadHandler(
	fileRepository repository.FileRepository,
	signer DownloadSigner,
	downloadURLTTL time.Duration,
) *DownloadHandler {
	return &DownloadHandler{
		fileRepository: fileRepository,
		signer:         signer,
		downloadURLTTL: downloadURLTTL,
	}
}

type DownloadCommand struct {
	FileID  string
	OwnerID string
}

type DownloadResult struct {
	URL       string
	ExpiresAt time.Time
}

func (h *DownloadHandler) Handle(ctx context.Context, cmd DownloadCommand) (*DownloadResult, error) {
	fileID := strings.TrimSpace(cmd.FileID)
	ownerID := strings.TrimSpace(cmd.OwnerID)
	if fileID == "" {
		return nil, models.ErrInvalidFileID
	}
	if ownerID == "" {
		return nil, models.ErrInvalidFileOwner
	}

	meta, err := h.fileRepository.GetByID(ctx, fileID)
	if errors.Is(err, models.ErrResourceNotFound) {
		return nil, models.ErrResourceNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get file metadata: %w", err)
	}

	// Safe lie: foreign-owned files report the same not-found as missing ones,
	// so probing ids reveals nothing.
	if meta == nil || meta.OwnerID != ownerID {
		return nil, models.ErrResourceNotFound
	}

	url, err := h.signer.PresignDownload(ctx, meta.StorageKey, h.downloadURLTTL)
	if err != nil {
		return nil, err
	}

	return &DownloadResult{
		URL:       url,
		ExpiresAt: time.Now().UTC().Add(h.downloadURLTTL),
	}, nil
}
