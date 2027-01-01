package file

import (
	"context"
	"errors"
	"file-service/internal/domain/models"
	"file-service/internal/domain/repository"
	userdomain "file-service/internal/domain/user"
	"fmt"
	"mime"
	"strings"
	"time"
)

func normalizeContentType(value string) string {
	mediaType, _, err := mime.ParseMediaType(value)
	if err != nil {
		return strings.ToLower(strings.TrimSpace(value))
	}
	return mediaType
}

type ObjectInspector interface {
	Stat(ctx context.Context, key string) (*models.ObjectInfo, error)
}

type ConfirmHandler struct {
	fileRepository repository.FileRepository
	userService    userdomain.Client
	inspector      ObjectInspector
	grants         *GrantSigner
}

func NewConfirmHandler(
	fileRepository repository.FileRepository,
	userService userdomain.Client,
	inspector ObjectInspector,
	grants *GrantSigner,
) *ConfirmHandler {
	return &ConfirmHandler{
		fileRepository: fileRepository,
		userService:    userService,
		inspector:      inspector,
		grants:         grants,
	}
}

type ConfirmCommand struct {
	FileID     string
	OwnerID    string
	GrantToken string
}

func (h *ConfirmHandler) Handle(ctx context.Context, cmd ConfirmCommand) (*models.FileMetadata, error) {
	fileID := strings.TrimSpace(cmd.FileID)
	ownerID := strings.TrimSpace(cmd.OwnerID)
	grantToken := strings.TrimSpace(cmd.GrantToken)

	if fileID == "" {
		return nil, models.ErrInvalidFileID
	}
	if ownerID == "" {
		return nil, models.ErrInvalidFileOwner
	}
	if grantToken == "" {
		return nil, models.ErrInvalidGrant
	}

	claims, err := h.grants.Verify(grantToken)
	if err != nil {
		return nil, err
	}
	if claims.JTI != fileID || claims.OwnerID != ownerID {
		return nil, models.ErrInvalidGrant
	}

	obj, err := h.inspector.Stat(ctx, claims.StorageKey)
	if errors.Is(err, models.ErrObjectNotFound) {
		return nil, models.ErrUploadIncomplete
	}
	if err != nil {
		return nil, fmt.Errorf("stat object: %w", err)
	}
	if obj.Size != claims.Size ||
		normalizeContentType(obj.ContentType) != normalizeContentType(claims.ContentType) {
		return nil, fmt.Errorf("object does not match upload grant: %w", models.ErrUploadIncomplete)
	}

	existing, err := h.fileRepository.GetByIdentity(
		ctx,
		claims.OwnerID,
		claims.ParentID,
		claims.Name,
		claims.ContentType,
	)
	if err != nil && !errors.Is(err, models.ErrResourceNotFound) {
		return nil, fmt.Errorf("find existing file: %w", err)
	}

	if existing != nil && existing.StorageKey == claims.StorageKey && existing.Etag == obj.Etag {
		return existing, nil
	}

	now := time.Now().UTC().Truncate(time.Microsecond)

	target := &models.FileMetadata{
		ID:          claims.JTI,
		Name:        claims.Name,
		Size:        obj.Size,
		ContentType: claims.ContentType,
		StorageKey:  claims.StorageKey,
		Etag:        obj.Etag,
		ParentID:    claims.ParentID,
		OwnerID:     claims.OwnerID,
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

	info, err := h.userService.GetStorage(ctx, claims.OwnerID)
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
		if _, err := h.userService.SetStorageUsage(ctx, claims.OwnerID, newUsed, previousUsed); err != nil {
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

			if _, rbErr := h.userService.SetStorageUsage(rollbackCtx, claims.OwnerID, previousUsed, newUsed); rbErr != nil {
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
