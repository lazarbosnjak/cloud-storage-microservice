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
		size uint64,
		contentType string,
		ttl time.Duration,
	) (*models.UploadGrant, error)
}

type PresignHandler struct {
	fileRepository   repository.FileRepository
	folderRepository repository.FolderRepository
	userService      userdomain.Client
	signer           UploadSigner
	grants           *GrantSigner
	uploadURLTTL     time.Duration
	grantTTL         time.Duration
	maxUploadSize    int64
}

func NewPresignHandler(
	fileRepo repository.FileRepository,
	folderRepo repository.FolderRepository,
	userService userdomain.Client,
	signer UploadSigner,
	grants *GrantSigner,
	uploadURLTTL time.Duration,
	grantTTL time.Duration,
	maxUploadSize int64,
) *PresignHandler {
	return &PresignHandler{
		fileRepository:   fileRepo,
		folderRepository: folderRepo,
		userService:      userService,
		signer:           signer,
		grants:           grants,
		uploadURLTTL:     uploadURLTTL,
		grantTTL:         grantTTL,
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
	FileID     string
	UploadURL  string
	FormFields map[string]string
	GrantToken string
}

func (h *PresignHandler) Handle(ctx context.Context, cmd PresignCommand) (*PresignResult, error) {
	name := strings.TrimSpace(cmd.Name)
	contentType := strings.ToLower(strings.TrimSpace(cmd.ContentType))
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

	existing, err := h.fileRepository.GetByIdentity(ctx, ownerID, cmd.ParentID, name, contentType)
	if err != nil && !errors.Is(err, models.ErrResourceNotFound) {
		return nil, fmt.Errorf("find existing file: %w", err)
	}

	info, err := h.userService.GetStorage(ctx, ownerID)
	if err != nil {
		return nil, fmt.Errorf("get storage: %w", err)
	}

	available := info.Available
	if existing != nil {
		available += int64(existing.Size)
	}

	maxBytes := h.maxUploadSize
	if available < maxBytes {
		if available <= 0 {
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
	grantID := hex.EncodeToString(idBytes)

	storageKey := fmt.Sprintf("users/%s/files/%s", ownerID, grantID)

	uploadGrant, err := h.signer.PresignUpload(ctx, storageKey, cmd.Size, contentType, h.uploadURLTTL)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	grantToken, err := h.grants.Sign(GrantClaims{
		Version:     1,
		JTI:         grantID,
		OwnerID:     ownerID,
		ParentID:    cmd.ParentID,
		Name:        name,
		ContentType: contentType,
		Size:        cmd.Size,
		StorageKey:  storageKey,
		IssuedAt:    now,
		ExpiresAt:   now.Add(h.grantTTL),
	})
	if err != nil {
		return nil, fmt.Errorf("sign upload grant: %w", err)
	}

	return &PresignResult{
		FileID:     grantID,
		UploadURL:  uploadGrant.URL,
		FormFields: uploadGrant.FormFields,
		GrantToken: grantToken,
	}, nil
}
