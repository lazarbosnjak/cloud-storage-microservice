package file

import (
	"context"
	"errors"
	"file-service/internal/domain/models"
	"file-service/internal/domain/quota"
	"file-service/internal/domain/repository"
	"fmt"
	"strings"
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
	FileID      string
	OwnerID     string
	StorageKey  string
	Name        string
	ParentID    string
	ContentType string
}

func (h *ConfirmHandler) Handle(ctx context.Context, cmd ConfirmCommand) (*models.FileMetadata, error) {
	fileID := cmd.FileID
	ownerID := cmd.OwnerID
	name := strings.TrimSpace(cmd.Name)
	contentType := strings.TrimSpace(cmd.ContentType)
	storageKey := strings.TrimSpace(cmd.StorageKey)

	if fileID == "" {
		return nil, models.ErrInvalidFileID
	}
	if ownerID == "" {
		return nil, models.ErrInvalidFileOwner
	}
	if name == "" {
		return nil, models.ErrInvalidFileName
	}
	if contentType == "" {
		return nil, models.ErrInvalidFileContentType
	}
	// FIXME: Maybe better concatenation here. I am not 100% sure, but possible exploitation
	if storageKey == "" || strings.HasPrefix(storageKey, "users/"+ownerID+"/files/") {
		return nil, models.ErrInvalidFileStorageKey
	}

	obj, err := h.inspector.Stat(ctx, storageKey)
	if errors.Is(err, models.ErrObjectNotFound) {
		return nil, models.ErrUploadIncomplete
	}
	if err != nil {
		return nil, fmt.Errorf("stat object: %w", err)
	}

	existing, err := h.fileRepository.GetByNameAndParent(ctx, name, cmd.ParentID, ownerID)
	if err != nil && !errors.Is(err, models.ErrResourceNotFound) {
		return nil, fmt.Errorf("find existing file: %w", err)
	}

	if existing != nil && existing.Etag == obj.Etag {
		return existing, nil
	}

	now := time.Now().UTC().Truncate(time.Microsecond)

	target := &models.FileMetadata{
		ID:          fileID,
		Name:        name,
		Size:        obj.Size,
		ContentType: contentType,
		StorageKey:  storageKey,
		Etag:        obj.Etag,
		ParentID:    cmd.ParentID,
		OwnerID:     ownerID,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	// WARNING: delta ahead
	var delta int64
	if existing == nil {
		delta = int64(obj.Size)
	} else {
		target.ID = existing.ID
		target.CreatedAt = existing.CreatedAt
		if !now.After(existing.UpdatedAt) {
			now = existing.UpdatedAt.Add(time.Millisecond)
			target.UpdatedAt = now
		}
		delta = int64(obj.Size) - int64(existing.Size)
	}

	// SAGA
	if delta != 0 {
		if _, err := h.quotaClient.AdjustStorageUsage(ctx, ownerID, delta); err != nil {
			return nil, fmt.Errorf("adjust storage: %w", err)
		}
	}

	persist := func() error {
		if existing == nil {
			return h.fileRepository.Create(ctx, target)
		}
		return h.fileRepository.UpdateVersion(ctx, target, existing.UpdatedAt)
	}

	if err := persist(); err != nil {
		if delta != 0 {
			rollbackCtx, cancel := context.WithTimeout(
				context.WithoutCancel(ctx), 5*time.Second,
			)
			defer cancel()
			if _, rbErr := h.quotaClient.AdjustStorageUsage(rollbackCtx, ownerID, -delta); rbErr != nil {
				return nil, errors.Join(
					fmt.Errorf("persist file: %w", err),
					fmt.Errorf("rollback storage: %w", rbErr),
				)
			}
		}
		return nil, fmt.Errorf("persist file: %w", err)
	}

	return target, nil
}
