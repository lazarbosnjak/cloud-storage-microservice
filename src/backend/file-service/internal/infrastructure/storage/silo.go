package storage

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"file-service/internal/domain/models"
	"file-service/internal/startup/config"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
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

	caCert, err := os.ReadFile(cfg.TLSConfigFiles.CAFile)
	if err != nil {
		return nil, fmt.Errorf("read CA cert: %w", err)
	}
	caPool := x509.NewCertPool()
	caPool.AppendCertsFromPEM(caCert)

	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			RootCAs:    caPool,
			MinVersion: tls.VersionTLS12,
		},
	}

	client, err := minio.New(cfg.SiloEndpoint, &minio.Options{
		Creds:     credentials.NewStaticV4(cfg.SiloAccessKey, cfg.SiloSecretKey, ""),
		Secure:    true,
		Region:    cfg.SiloRegion,
		Transport: transport,
	})
	if err != nil {
		slog.Error("create silo client", "error", err)
		return nil, fmt.Errorf("failed to create Silo client: %w", err)
	}

	presignClient, err := minio.New(cfg.SiloPublicEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.SiloAccessKey, cfg.SiloSecretKey, ""),
		Secure: true,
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
		return nil, fmt.Errorf("silo bucket %q does not exist; run the Silo bootstrap first", cfg.SiloBucket)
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

	headerMap := http.Header{}
	headerMap.Set("If-None-Match", "*")
	if contentType != "" {
		headerMap.Set("Content-Type", contentType)
	}

	url, err := s.presignClient.PresignHeader(
		ctx,
		http.MethodPut,
		s.bucket,
		key,
		ttl,
		nil,
		headerMap,
	)
	if err != nil {
		return nil, fmt.Errorf("presign upload: %w", err)
	}

	headers := make(map[string]string, len(headerMap))
	for k, v := range headerMap {
		if len(v) > 0 {
			headers[k] = v[0]
		}
	}

	return &models.UploadGrant{
		URL:     url.String(),
		Headers: headers,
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
	return &models.ObjectInfo{
		Size:         uint64(info.Size),
		ContentType:  info.ContentType,
		Etag:         info.ETag,
		LastModified: info.LastModified,
	}, nil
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

func (s *SiloClient) ListObjects(ctx context.Context) ([]string, error) {
	var keys []string
	for obj := range s.client.ListObjects(ctx, s.bucket, minio.ListObjectsOptions{
		Recursive: true,
	}) {
		if obj.Err != nil {
			return nil, fmt.Errorf("list objects: %w", obj.Err)
		}
		keys = append(keys, obj.Key)
	}
	return keys, nil
}

func (s *SiloClient) DeleteObject(ctx context.Context, key string) error {
	if err := s.client.RemoveObject(ctx, s.bucket, key, minio.RemoveObjectOptions{}); err != nil {
		return fmt.Errorf("delete object %q: %w", key, err)
	}
	return nil
}

func (s *SiloClient) GetObject(ctx context.Context, key string) (io.ReadCloser, error) {
	object, err := s.client.GetObject(ctx, s.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("get object %q: %w", key, err)
	}
	return object, nil
}

func (s *SiloClient) PutObject(
	ctx context.Context,
	key string,
	reader io.Reader,
	size int64,
	contentType string,
) error {
	opts := minio.PutObjectOptions{
		ContentType: contentType,
	}
	_, err := s.client.PutObject(ctx, s.bucket, key, reader, size, opts)
	if err != nil {
		return fmt.Errorf("put object %q: %w", key, err)
	}
	return nil
}
