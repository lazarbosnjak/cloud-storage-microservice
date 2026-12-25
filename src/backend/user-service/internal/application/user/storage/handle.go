package storage

import (
	"context"
	"strings"

	"user-service/internal/domain"
)

type Repository interface {
	GetStorage(ctx context.Context, userID string) (domain.StorageInfo, error)
	SetStorageUsage(ctx context.Context, userID string, used int64, expectedUsed int64) (domain.StorageInfo, error)
}

type UserHandler struct {
	repository Repository
}

func NewHandler(repository Repository) *UserHandler {
	return &UserHandler{
		repository: repository,
	}
}

func (h *UserHandler) GetStorage(
	ctx context.Context,
	userID string,
) (domain.StorageInfo, error) {
	userID = strings.TrimSpace(userID)

	if userID == "" {
		return domain.StorageInfo{}, domain.ErrInvalidUserID
	}

	return h.repository.GetStorage(ctx, userID)
}

func (h *UserHandler) SetStorageUsage(ctx context.Context, userID string, used int64, expectedUsed int64) (domain.StorageInfo, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return domain.StorageInfo{}, domain.ErrInvalidUserID
	}
	if used < 0 || expectedUsed < 0 {
		return domain.StorageInfo{}, domain.ErrInvalidStorageUsage
	}
	return h.repository.SetStorageUsage(ctx, userID, used, expectedUsed)
}
