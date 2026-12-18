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
		// FIXME: Timeout time could be set from config. To be discussed...
		rollbackCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()

		// FIXME: This now changes on false negative... F*CK AdjustStorage!
		if _, rollbackErr := h.quotaClient.AdjustStorageUsage(rollbackCtx, fileMetadata.OwnerID, -delta); rollbackErr != nil {
			return nil, errors.Join(
				fmt.Errorf("active file: %w", err),
				fmt.Errorf("rollback storage: %w", rollbackErr),
			)
		}

		// FIXME: There may be fancier solutions to this problem. This one is kinda expensive.
		// Problem was that MarkActive could return false negative.
		// result.MatchedCount would return > 0 if it matches with id, but since we are filtering it with status pending and
		// at the same time changing status to active. That means that result.MatchedCount would be equals to 0 even if
		// operation was successfull and return us an error.
		latest, getErr := h.fileRepository.GetByID(ctx, fileID)
		if getErr == nil && latest != nil && latest.OwnerID == ownerID && latest.Status == models.StatusActive {
			return latest, nil
		}

		return nil, fmt.Errorf("active file: %w", err)
	}
	fileMetadata.Status = models.StatusActive
	fileMetadata.Size = obj.Size
	fileMetadata.UpdatedAt = now
	return fileMetadata, nil
}
