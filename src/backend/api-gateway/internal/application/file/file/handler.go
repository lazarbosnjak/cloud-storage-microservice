package file

import (
	"context"

	appfile "api-gateway/internal/application/file"
)

type Handler struct {
	client appfile.Client
}

func NewHandler(client appfile.Client) *Handler {
	return &Handler{
		client: client,
	}
}

func (h *Handler) GetFile(ctx context.Context, id string, ownerID string) (*appfile.FileMetadata, error) {
	return h.client.GetFile(ctx, id, ownerID)
}

func (h *Handler) RenameFile(ctx context.Context, id, ownerID, name string) error {
	return h.client.RenameFile(ctx, id, ownerID, name)
}

func (h *Handler) PresignUpload(ctx context.Context, input appfile.PresignUploadInput, ownerID string) (*appfile.PresignUploadResult, error) {
	return h.client.PresignUpload(ctx, input, ownerID)
}

func (h *Handler) ConfirmUpload(ctx context.Context, input appfile.ConfirmUploadInput, ownerID string) (*appfile.FileMetadata, error) {
	return h.client.ConfirmUpload(ctx, input, ownerID)
}

func (h *Handler) PresignDownload(ctx context.Context, id string, ownerID string) (*appfile.DownloadResult, error) {
	return h.client.PresignDownload(ctx, id, ownerID)
}

func (h *Handler) StartBatchDownload(ctx context.Context, fileIDs []string, folderIDs []string, ownerID string) (*appfile.BatchDownloadStartResult, error) {
	return h.client.StartBatchDownload(ctx, fileIDs, folderIDs, ownerID)
}

func (h *Handler) GetBatchDownloadStatus(ctx context.Context, jobID, ownerID string) (*appfile.BatchDownloadStatusResult, error) {
	return h.client.GetBatchDownloadStatus(ctx, jobID, ownerID)
}
