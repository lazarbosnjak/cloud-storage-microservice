package storage

import (
	"context"
	"file-service/internal/startup/config"
	"fmt"
	"io"
	"log/slog"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type SiloClient struct {
	client *minio.Client
	bucket string
}

func NewSiloClient(ctx context.Context, cfg *config.Config) (*SiloClient, error) {
	client, err := minio.New(cfg.SiloEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.SiloAccessKey, cfg.SiloSecretKey, ""),
		Secure: false,
	})
	if err != nil {
		slog.Error("create silo client", "error", err)
		return nil, fmt.Errorf("failed to create Silo client: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, cfg.SiloPingTimeout)
	defer cancel()

	exists, err := client.BucketExists(pingCtx, cfg.SiloBucket)
	if err != nil {
		slog.Error("connecting to silo", "error", err)
		return nil, fmt.Errorf("failed to reach Silo: %w", err)
	}

	if !exists {
		if err := client.MakeBucket(pingCtx, cfg.SiloBucket, minio.MakeBucketOptions{}); err != nil {
			slog.Error("create bucket", "error", err)
			return nil, fmt.Errorf("failed to create bucket %q: %w", cfg.SiloBucket, err)
		}
	}

	return &SiloClient{
		client: client,
		bucket: cfg.SiloBucket,
	}, nil
}

func (s *SiloClient) PutProbe(ctx context.Context, key string, r io.Reader, size int64) error {
	_, err := s.client.PutObject(ctx, s.bucket, key, r, size, minio.PutObjectOptions{})

	return err
}
