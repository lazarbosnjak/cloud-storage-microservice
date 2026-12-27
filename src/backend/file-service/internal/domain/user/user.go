package userdomain

import (
	"context"
)

type StorageInfo struct {
	Quota     int64
	Used      int64
	Available int64
}

type Client interface {
	GetStorage(ctx context.Context, userID string) (StorageInfo, error)
	SetStorageUsage(ctx context.Context, userID string, used int64, expectedUsed int64) (StorageInfo, error)
}
