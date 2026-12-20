package file

import (
	"context"
	"errors"
	"file-service/internal/domain/models"
	"file-service/internal/domain/repository"
	userdomain "file-service/internal/domain/user"
	"fmt"
	"strings"
	"time"
)

type ObjectInspector interface {
	Stat(ctx context.Context, key string) (*models.ObjectInfo, error)
}

type ConfirmHandler struct {
	fileRepository repository.FileRepository
	userService    userdomain.Client
	inspector      ObjectInspector
}

func NewConfirmHandler(
	fileRepository repository.FileRepository,
	userService userdomain.Client,
	inspector ObjectInspector,
) *ConfirmHandler {
	return &ConfirmHandler{fileRepository: fileRepository, userService: userService, inspector: inspector}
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
	// FIXME: Maybe better concatenation here. I am not 100% sure, but it seems like exploitation might be possible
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

	oldSize := int64(0)
	if existing != nil {
		target.ID = existing.ID
		target.CreatedAt = existing.CreatedAt
		if !now.After(existing.UpdatedAt) {
			now = existing.UpdatedAt.Add(time.Millisecond)
			target.UpdatedAt = now
		}
		oldSize = int64(existing.Size)
	}

	info, err := h.userService.GetStorage(ctx, ownerID)
	if err != nil {
		return nil, fmt.Errorf("get storage usage: %w", err)
	}

	previousUsed := info.Used
	newUsed := previousUsed - oldSize + int64(obj.Size)
	if newUsed < 0 {
		return nil, models.ErrInvalidStorageUsage
	}
	if newUsed > info.Quota {
		return nil, models.ErrInsufficientStorage
	}

	if newUsed != previousUsed {
		if _, err := h.userService.SetStorageUsage(ctx, ownerID, newUsed, previousUsed); err != nil {
			return nil, fmt.Errorf("set storage usage: %w", err)
		}
	}

	persist := func() error {
		if existing == nil {
			return h.fileRepository.Create(ctx, target)
		}
		return h.fileRepository.UpdateVersion(ctx, target, existing.UpdatedAt)
	}

	if err := persist(); err != nil {
		if newUsed != previousUsed {
			rollbackCtx, cancel := context.WithTimeout(
				context.WithoutCancel(ctx),
				5*time.Second,
			)
			defer cancel()

			if _, rbErr := h.userService.SetStorageUsage(rollbackCtx, ownerID, previousUsed, newUsed); rbErr != nil {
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
