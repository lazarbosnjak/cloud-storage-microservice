package file

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"file-service/internal/domain/models"
	"file-service/internal/domain/repository"
	userdomain "file-service/internal/domain/user"
	"fmt"
	"strings"
	"time"
)

type UploadSigner interface {
	PresignUpload(
		ctx context.Context,
		key string,
		maxBytes int64,
		contentType string,
		ttl time.Duration,
	) (*models.UploadGrant, error)
}

type PresignHandler struct {
	fileRepository   repository.FileRepository
	folderRepository repository.FolderRepository
	userService      userdomain.Client
	signer           UploadSigner
	uploadURLTTL     time.Duration
	maxUploadSize    int64
}

func NewPresignHanlder(
	fileRepo repository.FileRepository,
	folderRepo repository.FolderRepository,
	userService userdomain.Client,
	signer UploadSigner,
	uploadURLTTL time.Duration,
	maxUploadSize int64,
) *PresignHandler {
	return &PresignHandler{
		fileRepository:   fileRepo,
		folderRepository: folderRepo,
		userService:      userService,
		signer:           signer,
		uploadURLTTL:     uploadURLTTL,
		maxUploadSize:    maxUploadSize,
	}
}

type PresignCommand struct {
	Name        string
	Size        uint64
	ContentType string
	ParentID    string
	OwnerID     string
}

type PresignResult struct {
	FileID         string
	StorageKey     string
	UploadURL      string
	FormFileds     map[string]string
	ReplacesFileID string
}

func (h *PresignHandler) Handle(ctx context.Context, cmd PresignCommand) (*PresignResult, error) {
	name := strings.TrimSpace(cmd.Name)
	contentType := strings.TrimSpace(cmd.ContentType)
	ownerID := strings.TrimSpace(cmd.OwnerID)

	if name == "" {
		return nil, models.ErrInvalidFileName
	}
	if ownerID == "" {
		return nil, models.ErrInvalidFileOwner
	}
	if cmd.Size == 0 || cmd.Size > uint64(h.maxUploadSize) {
		return nil, models.ErrInvalidFileSize
	}
	if contentType == "" {
		return nil, models.ErrInvalidFileContentType
	}

	if cmd.ParentID != "" {
		parent, err := h.folderRepository.GetByID(ctx, cmd.ParentID)
		if errors.Is(err, models.ErrResourceNotFound) {
			return nil, models.ErrInvalidFileParent
		}
		if err != nil {
			return nil, fmt.Errorf("get parent folder: %w", err)
		}
		if parent == nil || parent.OwnerID != ownerID {
			return nil, models.ErrInvalidFileParent
		}
	}

	existing, err := h.fileRepository.GetByNameAndParent(ctx, name, cmd.ParentID, ownerID)
	if err != nil && !errors.Is(err, models.ErrResourceNotFound) {
		return nil, fmt.Errorf("find existing file: %w", err)
	}
	if existing != nil {
		return nil, models.ErrDuplicateFileName
	}

	info, err := h.userService.GetStorage(ctx, ownerID)
	if err != nil {
		return nil, fmt.Errorf("get storage: %w", err)
	}

	available := info.Available
	available += int64(existing.Size)

	maxBytes := h.maxUploadSize
	if info.Available < maxBytes {
		if info.Available <= 0 {
			return nil, models.ErrInsufficientStorage
		}
		maxBytes = available
	}
	if cmd.Size > uint64(maxBytes) {
		return nil, models.ErrInsufficientStorage
	}

	idBytes := make([]byte, 16)
	if _, err := rand.Read(idBytes); err != nil {
		return nil, fmt.Errorf("generate file ID: %w", err)
	}
	id := hex.EncodeToString(idBytes)

	// TODO: check if blob at the end is necessary
	storageKey := fmt.Sprintf("users/%s/files/%s/blob", ownerID, id)

	grant, err := h.signer.PresignUpload(ctx, storageKey, maxBytes, contentType, h.uploadURLTTL)
	if err != nil {
		return nil, err
	}

	result := &PresignResult{
		FileID:     id,
		StorageKey: storageKey,
		UploadURL:  grant.URL,
		FormFileds: grant.FormFileds,
	}
	result.ReplacesFileID = existing.ID

	return result, nil
}
