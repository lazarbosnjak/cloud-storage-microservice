package grpc

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"file-service/internal/application/file"
	"file-service/internal/application/folder"
	"file-service/internal/application/ping"
	"file-service/internal/domain/models"

	pb "proto/file"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TODO: split this file in multiple smaller ones. It would be easier to change and more readable.

type Server struct {
	pb.UnimplementedFileServer

	pingHandler            *ping.Handler
	createFolderHandler    *folder.CreateHandler
	renameFileHandler      *file.RenameHandler
	renameFolderHandler    *folder.RenameHandler
	listContentsHandler    *folder.ListContentsHandler
	getFileHandler         *file.GetHandler
	getFolderHandler       *folder.GetHandler
	presignUploadHandler   *file.PresignHandler
	confirmUploadHandler   *file.ConfirmHandler
	presignDownloadHandler *file.DownloadHandler
	batchDownloadHandler   *file.BatchDownloadHandler
}

func NewServer(
	pingHandler *ping.Handler,
	createFolderHandler *folder.CreateHandler,
	renameFileHandler *file.RenameHandler,
	renameFolderHandler *folder.RenameHandler,
	listContentsHandler *folder.ListContentsHandler,
	getFileHandler *file.GetHandler,
	getFolderHandler *folder.GetHandler,
	presignUploadHandler *file.PresignHandler,
	confirmUploadHandler *file.ConfirmHandler,
	presignDownloadHandler *file.DownloadHandler,
	batchDownloadHandler   *file.BatchDownloadHandler,
) *Server {
	return &Server{
		pingHandler:            pingHandler,
		createFolderHandler:    createFolderHandler,
		renameFileHandler:      renameFileHandler,
		renameFolderHandler:    renameFolderHandler,
		listContentsHandler:    listContentsHandler,
		getFileHandler:         getFileHandler,
		getFolderHandler:       getFolderHandler,
		presignUploadHandler:   presignUploadHandler,
		confirmUploadHandler:   confirmUploadHandler,
		presignDownloadHandler: presignDownloadHandler,
		batchDownloadHandler:   batchDownloadHandler,
	}
}

func mapError(err error) error {
	switch {
	case errors.Is(err, models.ErrInsufficientStorage):
		slog.Warn("file upload rejected: insufficient storage")
		return status.Error(codes.ResourceExhausted, "insufficient storage")

	case errors.Is(err, models.ErrUserNotFound):
		return status.Error(codes.NotFound, "user not found")

	case errors.Is(err, models.ErrInvalidStorageUsage):
		slog.Warn("invalid storage usage")
		return status.Error(codes.FailedPrecondition, "invalid storage usage")

	case errors.Is(err, models.ErrStorageUnavailable):
		slog.Error("user storage unavailable", "err", err)
		return status.Error(codes.Unavailable, "user storage unavailable")

	case errors.Is(err, models.ErrFileAlreadyExists):
		return status.Error(codes.AlreadyExists, "file with the same name already exists")

	case errors.Is(err, models.ErrFileVersionConflict):
		slog.Warn("file version conflict")
		return status.Error(codes.Aborted, "file version conflict")

	case errors.Is(err, models.ErrResourceNotFound),
		errors.Is(err, models.ErrInvalidFolderParent),
		errors.Is(err, models.ErrInvalidFileParent):
		return status.Error(codes.NotFound, "resource not found")

	case errors.Is(err, models.ErrInvalidFileID),
		errors.Is(err, models.ErrInvalidFolderID),
		errors.Is(err, models.ErrInvalidFileName),
		errors.Is(err, models.ErrInvalidFolderName),
		errors.Is(err, models.ErrInvalidFileOwner),
		errors.Is(err, models.ErrInvalidFolderOwner),
		errors.Is(err, models.ErrInvalidFileSize),
		errors.Is(err, models.ErrInvalidFileContentType),
		errors.Is(err, models.ErrInvalidFileStorageKey):
		return status.Error(codes.InvalidArgument, err.Error())

	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, err.Error())

	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, err.Error())

	case errors.Is(err, models.ErrUploadIncomplete):
		return status.Error(codes.FailedPrecondition, "upload not completed")

	case errors.Is(err, models.ErrGrantExpired):
		return status.Error(codes.FailedPrecondition, "upload grant expired")

	case errors.Is(err, models.ErrInvalidGrant):
		return status.Error(codes.InvalidArgument, "invalid upload grant")

	case errors.Is(err, models.ErrInvalidFileID):
		return status.Error(codes.InvalidArgument, err.Error())

	default:
		slog.Error("file service RPC failed", "err", err)
		return status.Error(codes.Internal, "internal server error")
	}
}

func formatTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}

	return value.UTC().Format(time.RFC3339Nano)
}

func toFileMetadataReply(
	value *models.FileMetadata,
) *pb.FileMetadataReply {
	return &pb.FileMetadataReply{
		Id:          value.ID,
		Name:        value.Name,
		Size:        value.Size,
		ContentType: value.ContentType,
		ParentId:    value.ParentID,
		OwnerId:     value.OwnerID,
		CreatedAt:   formatTime(value.CreatedAt),
		UpdatedAt:   formatTime(value.UpdatedAt),
	}
}

func toFolderMetadataReply(
	value *models.FolderMetadata,
) *pb.FolderMetadataReply {
	return &pb.FolderMetadataReply{
		Id:        value.ID,
		Name:      value.Name,
		ParentId:  value.ParentID,
		OwnerId:   value.OwnerID,
		CreatedAt: formatTime(value.CreatedAt),
		UpdatedAt: formatTime(value.UpdatedAt),
	}
}

func (s *Server) Ping(
	ctx context.Context,
	_ *pb.PingRequest,
) (*pb.PingReply, error) {
	message, err := s.pingHandler.Handle(ctx)
	if err != nil {
		return nil, mapError(err)
	}

	return &pb.PingReply{Message: message}, nil
}

func (s *Server) CreateFolder(
	ctx context.Context,
	req *pb.CreateFolderRequest,
) (*pb.CreateFolderReply, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"request cannot be nil",
		)
	}

	result, err := s.createFolderHandler.Handle(
		ctx,
		folder.CreateCommand{
			Name:     req.GetName(),
			ParentID: req.GetParentId(),
			OwnerID:  req.GetOwnerId(),
		},
	)
	if err != nil {
		return nil, mapError(err)
	}

	return &pb.CreateFolderReply{
		Id:        result.ID,
		Name:      result.Name,
		ParentId:  result.ParentID,
		OwnerId:   result.OwnerID,
		CreatedAt: formatTime(result.CreatedAt),
	}, nil
}

func (s *Server) RenameFile(
	ctx context.Context,
	req *pb.RenameFileRequest,
) (*pb.RenameFileReply, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"request cannot be nil",
		)
	}

	err := s.renameFileHandler.Handle(
		ctx,
		file.RenameCommand{
			ID:      req.GetId(),
			OwnerID: req.GetOwnerId(),
			Name:    req.GetName(),
		},
	)
	if err != nil {
		return nil, mapError(err)
	}

	return &pb.RenameFileReply{}, nil
}

func (s *Server) RenameFolder(
	ctx context.Context,
	req *pb.RenameFolderRequest,
) (*pb.RenameFolderReply, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"request cannot be nil",
		)
	}

	err := s.renameFolderHandler.Handle(
		ctx,
		folder.RenameCommand{
			ID:      req.GetId(),
			OwnerID: req.GetOwnerId(),
			Name:    req.GetName(),
		},
	)
	if err != nil {
		return nil, mapError(err)
	}

	return &pb.RenameFolderReply{}, nil
}

func (s *Server) ListFolderContents(
	ctx context.Context,
	req *pb.ListFolderContentsRequest,
) (*pb.ListFolderContentsReply, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"request cannot be nil",
		)
	}

	result, err := s.listContentsHandler.Handle(
		ctx,
		folder.ListContentsQuery{
			FolderID: req.GetFolderId(),
			OwnerID:  req.GetOwnerId(),
		},
	)
	if err != nil {
		return nil, mapError(err)
	}

	reply := &pb.ListFolderContentsReply{
		Folders: make([]*pb.FolderMetadataReply, 0, len(result.Folders)),
		Files:   make([]*pb.FileMetadataReply, 0, len(result.Files)),
	}

	for _, folderMetadata := range result.Folders {
		reply.Folders = append(
			reply.Folders,
			toFolderMetadataReply(folderMetadata),
		)
	}

	for _, fileMetadata := range result.Files {
		reply.Files = append(
			reply.Files,
			toFileMetadataReply(fileMetadata),
		)
	}

	return reply, nil
}

func (s *Server) GetFile(
	ctx context.Context,
	req *pb.GetFileRequest,
) (*pb.FileMetadataReply, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"request cannot be nil",
		)
	}

	result, err := s.getFileHandler.Handle(
		ctx,
		file.GetQuery{
			ID:      req.GetId(),
			OwnerID: req.GetOwnerId(),
		},
	)
	if err != nil {
		return nil, mapError(err)
	}

	return toFileMetadataReply(result), nil
}

func (s *Server) GetFolder(
	ctx context.Context,
	req *pb.GetFolderRequest,
) (*pb.FolderMetadataReply, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"request cannot be nil",
		)
	}

	result, err := s.getFolderHandler.Handle(
		ctx,
		folder.GetQuery{
			ID:      req.GetId(),
			OwnerID: req.GetOwnerId(),
		},
	)
	if err != nil {
		return nil, mapError(err)
	}

	return toFolderMetadataReply(result), nil
}

func (s *Server) PresignUpload(
	ctx context.Context,
	req *pb.PresignUploadRequest,
) (*pb.PresignUploadReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request cannot be nil")
	}

	result, err := s.presignUploadHandler.Handle(
		ctx,
		file.PresignCommand{
			Name:        req.GetName(),
			Size:        req.GetSize(),
			ContentType: req.GetContentType(),
			ParentID:    req.GetParentId(),
			OwnerID:     req.GetOwnerId(),
		},
	)
	if err != nil {
		return nil, mapError(err)
	}

	return &pb.PresignUploadReply{
		FileId:     result.FileID,
		UploadUrl:  result.UploadURL,
		Headers:    result.Headers,
		GrantToken: result.GrantToken,
	}, nil
}

func (s *Server) ConfirmUpload(
	ctx context.Context,
	req *pb.ConfirmUploadRequest,
) (*pb.FileMetadataReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request cannot be nil")
	}

	result, err := s.confirmUploadHandler.Handle(
		ctx,
		file.ConfirmCommand{
			FileID:     req.GetFileId(),
			OwnerID:    req.GetOwnerId(),
			GrantToken: req.GetGrantToken(),
		},
	)
	if err != nil {
		return nil, mapError(err)
	}

	return toFileMetadataReply(result), nil
}

func (s *Server) PresignDownload(
	ctx context.Context,
	req *pb.PresignDownloadRequest,
) (*pb.PresignDownloadReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request cannot be nil")
	}

	result, err := s.presignDownloadHandler.Handle(
		ctx,
		file.DownloadCommand{
			FileID:  req.GetFileId(),
			OwnerID: req.GetOwnerId(),
		},
	)
	if err != nil {
		return nil, mapError(err)
	}

	return &pb.PresignDownloadReply{
		Url:       result.URL,
		ExpiresAt: formatTime(result.ExpiresAt),
	}, nil
}

func (s *Server) StartBatchDownload(
	ctx context.Context,
	req *pb.StartBatchDownloadRequest,
) (*pb.StartBatchDownloadReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request cannot be nil")
	}

	result, err := s.batchDownloadHandler.Start(
		ctx,
		file.BatchDownloadCommand{
			FileIDs:   req.GetFileIds(),
			FolderIDs: req.GetFolderIds(),
			OwnerID:   req.GetOwnerId(),
		},
	)
	if err != nil {
		return nil, mapError(err)
	}

	return &pb.StartBatchDownloadReply{
		JobId: result.JobID,
	}, nil
}

func (s *Server) GetBatchDownloadStatus(
	ctx context.Context,
	req *pb.GetBatchDownloadStatusRequest,
) (*pb.GetBatchDownloadStatusReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request cannot be nil")
	}

	result, err := s.batchDownloadHandler.GetStatus(
		ctx,
		req.GetJobId(),
		req.GetOwnerId(),
	)
	if err != nil {
		return nil, mapError(err)
	}

	return &pb.GetBatchDownloadStatusReply{
		Status: result.Status,
		Url:    result.URL,
	}, nil
}
