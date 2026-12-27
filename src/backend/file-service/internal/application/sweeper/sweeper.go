package sweeper

import (
	"context"
	"log/slog"
	"time"
)

type StorageKeysProvider interface {
	ListAllStorageKeys(ctx context.Context) ([]string, error)
}

type ObjectStore interface {
	ListObjects(ctx context.Context) ([]string, error)
	DeleteObject(ctx context.Context, key string) error
}

type Sweeper struct {
	storageKeys StorageKeysProvider
	objectStore ObjectStore
	interval    time.Duration
	enabled     bool
}

func NewSweeper(
	storageKeys StorageKeysProvider,
	objectStore ObjectStore,
	interval time.Duration,
	enabled bool,
) *Sweeper {
	return &Sweeper{
		storageKeys: storageKeys,
		objectStore: objectStore,
		interval:    interval,
		enabled:     enabled,
	}
}

func (s *Sweeper) Run(ctx context.Context) {
	if !s.enabled {
		slog.Info("sweeper is disabled")
		return
	}

	slog.Info("sweeper started", "interval", s.interval)

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	s.runOnce(ctx)

	for {
		select {
		case <-ctx.Done():
			slog.Info("sweeper stopped")
			return
		case <-ticker.C:
			s.runOnce(ctx)
		}
	}
}

func (s *Sweeper) runOnce(ctx context.Context) {
	slog.Info("sweeper run started")

	mongoKeys, err := s.storageKeys.ListAllStorageKeys(ctx)
	if err != nil {
		slog.Error("sweeper: failed to list MongoDB storage keys", "error", err)
		return
	}
	mongoKeySet := make(map[string]struct{}, len(mongoKeys))
	for _, k := range mongoKeys {
		mongoKeySet[k] = struct{}{}
	}
	slog.Info("sweeper: MongoDB storage keys", "count", len(mongoKeys))

	siloKeys, err := s.objectStore.ListObjects(ctx)
	if err != nil {
		slog.Error("sweeper: failed to list silo objects", "error", err)
		return
	}
	slog.Info("sweeper: silo objects", "count", len(siloKeys))

	var orphans []string
	for _, key := range siloKeys {
		if _, exists := mongoKeySet[key]; !exists {
			orphans = append(orphans, key)
		}
	}

	siloKeySet := make(map[string]struct{}, len(siloKeys))
	for _, k := range siloKeys {
		siloKeySet[k] = struct{}{}
	}
	var missing []string
	for _, key := range mongoKeys {
		if _, exists := siloKeySet[key]; !exists {
			missing = append(missing, key)
		}
	}

	if len(missing) > 0 {
		slog.Warn("sweeper: MongoDB records without silo objects (notification pending)",
			"count", len(missing),
			"keys", missing,
		)
		// TODO: emit notification event notifying user that their file is corrupted or gone.
		// Hopefully this never happens :)
	}

	for _, key := range orphans {
		slog.Info("sweeper: deleting orphaned object", "key", key)
		if err := s.objectStore.DeleteObject(ctx, key); err != nil {
			slog.Error("sweeper: failed to delete object", "key", key, "error", err)
			continue
		}
	}

	slog.Info("sweeper run completed",
		"orphans_deleted", len(orphans),
		"missing_in_silo", len(missing),
	)
}
