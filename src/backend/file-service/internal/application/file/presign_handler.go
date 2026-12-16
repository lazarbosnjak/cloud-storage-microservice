package file

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"file-service/internal/domain/models"
	"file-service/internal/domain/quota"
	"file-service/internal/domain/repository"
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
	fileRepository   repository.UploadRepository
	folderRepository repository.FolderRepository
	quotaClient      quota.Client
	signer           UploadSigner
	uploadURLTTL     time.Duration
	maxUploadSize    int64
}

func NewPresignHanlder(
	fileRepo repository.UploadRepository,
	folderRepo repository.FolderRepository,
	quotaClient quota.Client,
	signer UploadSigner,
	uploadURLTTL time.Duration,
	maxUploadSize int64,
) *PresignHandler {
	return &PresignHandler{
		fileRepository:   fileRepo,
		folderRepository: folderRepo,
		quotaClient:      quotaClient,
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
	Metadata   *models.FileMetadata
	UploadURL  string
	FormFileds map[string]string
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

	info, err := h.quotaClient.GetStorage(ctx, ownerID)
	if err != nil {
		return nil, fmt.Errorf("get storage quota: %w", err)
	}

	maxBytes := h.maxUploadSize
	if info.Available < maxBytes {
		if info.Available <= 0 {
			return nil, quota.ErrInsufficientStorage
		}
		maxBytes = info.Available
	}

	idBytes := make([]byte, 16)
	if _, err := rand.Read(idBytes); err != nil {
		return nil, fmt.Errorf("generate file ID: %w", err)
	}
	id := hex.EncodeToString(idBytes)

	storageKey := fmt.Sprintf("users/%s/files/%s/blob", ownerID, id)

	grant, err := h.signer.PresignUpload(ctx, storageKey, maxBytes, contentType, h.uploadURLTTL)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC().Truncate(time.Millisecond)
	metadata := &models.FileMetadata{
		ID:          id,
		Name:        name,
		Size:        0,
		ContentType: contentType,
		StorageKey:  storageKey,
		ParentID:    cmd.ParentID,
		OwnerID:     ownerID,
		Status:      models.StatusPending,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := h.fileRepository.Create(ctx, metadata); err != nil {
		return nil, fmt.Errorf("create pending: %w", err)
	}

	return &PresignResult{
		Metadata:   metadata,
		UploadURL:  grant.URL,
		FormFileds: grant.FormFileds,
	}, nil
}
