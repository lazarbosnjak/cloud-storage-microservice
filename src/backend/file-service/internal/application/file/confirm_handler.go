package file

import (
	"context"
	"errors"
	"file-service/internal/domain/models"
	"file-service/internal/domain/quota"
	"file-service/internal/domain/repository"
	"fmt"
	"time"
)

type ObjectInspector interface {
	Stat(ctx context.Context, key string) (*models.ObjectInfo, error)
}

type ConfirmHandler struct {
	fileRepository repository.FileRepository
	quotaClient    quota.Client
	inspector      ObjectInspector
}

func NewConfirmHandler(
	fileRepository repository.FileRepository,
	quotaClient quota.Client,
	inspector ObjectInspector,
) *ConfirmHandler {
	return &ConfirmHandler{fileRepository: fileRepository, quotaClient: quotaClient, inspector: inspector}
}

type ConfirmCommand struct {
	FileID  string
	OwnerID string
}

func (h *ConfirmHandler) Handle(ctx context.Context, cmd ConfirmCommand) (*models.FileMetadata, error) {
	fileID := cmd.FileID
	ownerID := cmd.OwnerID

	if fileID == "" {
		return nil, models.ErrInvalidFileID
	}
	if ownerID == "" {
		return nil, models.ErrInvalidFileOwner
	}

	fileMetadata, err := h.fileRepository.GetByID(ctx, fileID)
	if errors.Is(err, models.ErrResourceNotFound) {
		return nil, models.ErrResourceNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get file metadata: %w", err)
	}
	if fileMetadata == nil || fileMetadata.OwnerID != ownerID {
		return nil, models.ErrResourceNotFound
	}

	if fileMetadata.Status == models.StatusActive {
		return fileMetadata, nil
	}

	obj, err := h.inspector.Stat(ctx, fileMetadata.StorageKey)
	if errors.Is(err, models.ErrObjectNotFound) {
		return nil, models.ErrUploadIncomplete
	}
	if err != nil {
		return nil, fmt.Errorf("stat object: %w", err)
	}

	delta := int64(obj.Size)

	if _, err := h.quotaClient.AdjustStorageUsage(ctx, fileMetadata.OwnerID, delta); err != nil {
		return nil, fmt.Errorf("reserve storage: %w", err)
	}

	now := time.Now().UTC().Truncate(time.Millisecond)
	if err := h.fileRepository.MarkActive(ctx, fileMetadata.ID, obj.Size, now); err != nil {
		//FIXME: Timeout time could be set from config. To be discussed...
		rollbackCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()

		if _, rollbackErr := h.quotaClient.AdjustStorageUsage(rollbackCtx, fileMetadata.OwnerID, -delta); rollbackErr != nil {
			return nil, errors.Join(
				fmt.Errorf("active file: %w", err),
				fmt.Errorf("rollback storage: %w", rollbackErr),
			)
		}
		return nil, fmt.Errorf("active file: %w", err)
	}
	fileMetadata.Status = models.StatusActive
	fileMetadata.Size = obj.Size
	fileMetadata.UpdatedAt = now
	return fileMetadata, nil
}
