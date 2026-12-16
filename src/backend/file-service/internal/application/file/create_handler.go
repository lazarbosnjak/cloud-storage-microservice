package file

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"file-service/internal/domain/models"
	"file-service/internal/domain/repository"
)

type CreateHandler struct {
	fileRepository   repository.FileRepository
	folderRepository repository.FolderRepository
}

func NewCreateHandler(
	fileRepo repository.FileRepository,
	folderRepo repository.FolderRepository,
) *CreateHandler {
	return &CreateHandler{
		fileRepository:   fileRepo,
		folderRepository: folderRepo,
	}
}

type CreateCommand struct {
	Name        string
	Size        uint64
	ContentType string
	StorageKey  string
	ParentID    string
	OwnerID     string
}

func (h *CreateHandler) Handle(
	ctx context.Context,
	cmd CreateCommand,
) (*models.FileMetadata, error) {
	name := strings.TrimSpace(cmd.Name)
	contentType := strings.TrimSpace(cmd.ContentType)
	storageKey := strings.TrimSpace(cmd.StorageKey)
	parentID := strings.TrimSpace(cmd.ParentID)
	ownerID := strings.TrimSpace(cmd.OwnerID)

	if name == "" {
		return nil, models.ErrInvalidFileName
	}

	if ownerID == "" {
		return nil, models.ErrInvalidFileOwner
	}

	if cmd.Size == 0 {
		return nil, models.ErrInvalidFileSize
	}

	if contentType == "" {
		return nil, models.ErrInvalidFileContentType
	}

	if storageKey == "" {
		return nil, models.ErrInvalidFileStorageKey
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if parentID != "" {
		parent, err := h.folderRepository.GetByID(ctx, parentID)
		if err != nil {
			if errors.Is(err, models.ErrResourceNotFound) {
				return nil, models.ErrInvalidFileParent
			}
			return nil, fmt.Errorf("get parent folder: %w", err)
		}

		if parent == nil || parent.OwnerID != ownerID {
			return nil, models.ErrInvalidFileParent
		}
	}

	idBytes := make([]byte, 16)
	if _, err := rand.Read(idBytes); err != nil {
		return nil, fmt.Errorf("generate file ID: %w", err)
	}

	now := time.Now().UTC()

	metadata := &models.FileMetadata{
		ID:          hex.EncodeToString(idBytes),
		Name:        name,
		Size:        cmd.Size,
		ContentType: contentType,
		StorageKey:  storageKey,
		ParentID:    parentID,
		OwnerID:     ownerID,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := h.fileRepository.Create(ctx, metadata); err != nil {
		return nil, fmt.Errorf("create file metadata: %w", err)
	}

	return metadata, nil
}
