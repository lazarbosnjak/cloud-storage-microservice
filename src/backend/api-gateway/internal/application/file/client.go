package file

import "context"

type FileMetadata struct {
	ID          string
	Name        string
	Size        uint64
	ContentType string
	ParentID    string
	OwnerID     string
	CreatedAt   string
	UpdatedAt   string
}

type FolderMetadata struct {
	ID        string
	Name      string
	ParentID  string
	OwnerID   string
	CreatedAt string
	UpdatedAt string
}

type CreateFolderInput struct {
	Name     string
	ParentID string
	OwnerID  string
}

type CreatedFolder struct {
	ID        string
	Name      string
	ParentID  string
	OwnerID   string
	CreatedAt string
}

type FolderContents struct {
	Files   []*FileMetadata
	Folders []*FolderMetadata
}

type PresignUploadInput struct {
	Name        string
	Size        uint64
	ContentType string
	ParentID    string
}

type PresignUploadResult struct {
	FileID     string
	UploadURL  string
	Headers    map[string]string
	GrantToken string
}

type ConfirmUploadInput struct {
	FileID     string
	GrantToken string
}

type DownloadResult struct {
	URL       string
	ExpiresAt string
}

type BatchDownloadStartResult struct {
	JobID string
}

type BatchDownloadStatusResult struct {
	Status string
	URL    string
}

type Client interface {
	GetFile(ctx context.Context, id, ownerID string) (*FileMetadata, error)
	GetFolder(ctx context.Context, id, ownerID string) (*FolderMetadata, error)

	CreateFolder(ctx context.Context, input CreateFolderInput) (*CreatedFolder, error)

	RenameFile(ctx context.Context, id, ownerID, name string) error
	RenameFolder(ctx context.Context, id, ownerID, name string) error

	ListFolderContents(ctx context.Context, folderID, ownerID string) (*FolderContents, error)

	PresignUpload(ctx context.Context, input PresignUploadInput, ownerID string) (*PresignUploadResult, error)
	ConfirmUpload(ctx context.Context, input ConfirmUploadInput, ownerID string) (*FileMetadata, error)
	PresignDownload(ctx context.Context, id string, ownerID string) (*DownloadResult, error)
	StartBatchDownload(ctx context.Context, fileIDs []string, folderIDs []string, ownerID string) (*BatchDownloadStartResult, error)
	GetBatchDownloadStatus(ctx context.Context, jobID, ownerID string) (*BatchDownloadStatusResult, error)
}
