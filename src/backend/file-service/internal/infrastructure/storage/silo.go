package storage

import (
	"context"
	"file-service/internal/domain/models"
	"file-service/internal/startup/config"
	"fmt"
	"io"
	"log/slog"
	"time"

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

func (s *SiloClient) PresignUpload(
	ctx context.Context,
	key string,
	maxBytes int64,
	contentType string,
	ttl time.Duration,
) (*models.UploadGrant, error) {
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
	if err := policy.SetContentLengthRange(1, maxBytes); err != nil {
		return nil, fmt.Errorf("set size range in upload policy: %w", err)
	}

	url, formData, err := s.client.PresignedPostPolicy(ctx, policy)
	if err != nil {
		return nil, fmt.Errorf("presign upload: %w", err)
	}

	return &models.UploadGrant{
		URL:        url.String(),
		FormFileds: formData,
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
	url, err := s.client.PresignedGetObject(ctx, s.bucket, key, ttl, nil)
	if err != nil {
		return "", fmt.Errorf("presign download: %w", err)
	}
	return url.String(), nil
}
