package storage

import (
	"context"
	"file-service/internal/domain/models"
	"file-service/internal/startup/config"
	"fmt"
	"log/slog"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type SiloClient struct {
	client        *minio.Client // internal endpoint: StatObject, bucket bootstrap
	presignClient *minio.Client // public endpoint: signatures browsers can reach
	bucket        string
}

func NewSiloClient(ctx context.Context, cfg *config.Config) (*SiloClient, error) {
	client, err := minio.New(cfg.SiloEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.SiloAccessKey, cfg.SiloSecretKey, ""),
		Secure: false,
		Region: cfg.SiloRegion,
	})
	if err != nil {
		slog.Error("create silo client", "error", err)
		return nil, fmt.Errorf("failed to create Silo client: %w", err)
	}

	presignClient, err := minio.New(cfg.SiloPublicEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.SiloAccessKey, cfg.SiloSecretKey, ""),
		Secure: false,
		Region: cfg.SiloRegion,
	})
	if err != nil {
		slog.Error("create silo presign client", "error", err)
		return nil, fmt.Errorf("failed to create Silo presign client: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, cfg.SiloPingTimeout)
	defer cancel()

	exists, err := client.BucketExists(pingCtx, cfg.SiloBucket)
	if err != nil {
		slog.Error("connecting to silo", "error", err)
		return nil, fmt.Errorf("failed to reach Silo: %w", err)
	}

	if !exists {
		return nil, fmt.Errorf("Silo bucket %q does not exist; run the Silo bootstrap first", cfg.SiloBucket)
	}

	return &SiloClient{
		client:        client,
		presignClient: presignClient,
		bucket:        cfg.SiloBucket,
	}, nil
}

func (s *SiloClient) PresignUpload(
	ctx context.Context,
	key string,
	size uint64,
	contentType string,
	ttl time.Duration,
) (*models.UploadGrant, error) {
	if size == 0 || size > uint64(1<<63-1) {
		return nil, fmt.Errorf("invalid upload size")
	}
	policy := minio.NewPostPolicy()

	if err := policy.SetBucket(s.bucket); err != nil {
		return nil, fmt.Errorf("set bucket in upload policy: %w", err)
	}
	if err := policy.SetKey(key); err != nil {
		return nil, fmt.Errorf("set key in upload policy: %w", err)
	}
	if contentType != "" {
		if err := policy.SetContentType(contentType); err != nil {
			return nil, fmt.Errorf("set content-type in upload policy: %w", err)
		}
	}
	if err := policy.SetExpires(time.Now().UTC().Add(ttl)); err != nil {
		return nil, fmt.Errorf("set expiry in upload policy: %w", err)
	}
	if err := policy.SetContentLengthRange(int64(size), int64(size)); err != nil {
		return nil, fmt.Errorf("set size range in upload policy: %w", err)
	}

	url, formData, err := s.presignClient.PresignedPostPolicy(ctx, policy)
	if err != nil {
		return nil, fmt.Errorf("presign upload: %w", err)
	}

	return &models.UploadGrant{
		URL:        url.String(),
		FormFields: formData,
	}, nil
}

func (s *SiloClient) Stat(ctx context.Context, key string) (*models.ObjectInfo, error) {
	info, err := s.client.StatObject(ctx, s.bucket, key, minio.StatObjectOptions{})
	if err != nil {
		resp := minio.ToErrorResponse(err)
		if resp.Code == "NoSuchKey" {
			return nil, models.ErrObjectNotFound
		}
		return nil, fmt.Errorf("stat object: %w", err)
	}
	return &models.ObjectInfo{Size: uint64(info.Size), ContentType: info.ContentType, Etag: info.ETag}, nil
}

func (s *SiloClient) PresignDownload(
	ctx context.Context,
	key string,
	ttl time.Duration,
) (string, error) {
	url, err := s.presignClient.PresignedGetObject(ctx, s.bucket, key, ttl, nil)
	if err != nil {
		return "", fmt.Errorf("presign download: %w", err)
	}
	return url.String(), nil
}
