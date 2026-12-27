package grpc

import (
	"context"
	pb "proto/user"

	createuser "user-service/internal/application/user/create"
	"user-service/internal/application/user/getbyids"

	"user-service/internal/domain"
)

type Server struct {
	pb.UnimplementedUserServer
	CreateUserHandler    *createuser.Handler
	GetUsersByIdsHandler *getbyids.Handler
	StorageHandler       StorageHandler
}

type CreateUserHandler interface {
	Register(ctx context.Context, query createuser.Query) error
}

type StorageHandler interface {
	GetStorage(ctx context.Context, userID string) (domain.StorageInfo, error)
	SetStorageUsage(ctx context.Context, userID string, used int64, expectedUsed int64) (domain.StorageInfo, error)
}

type Handlers struct{}

func NewServer(
	createUserHandler *createuser.Handler,
	storageHandler StorageHandler,
	getUsersByIdsHandler *getbyids.Handler,
) *Server {
	return &Server{
		CreateUserHandler:    createUserHandler,
		GetUsersByIdsHandler: getUsersByIdsHandler,
		StorageHandler:       storageHandler,
	}
}
