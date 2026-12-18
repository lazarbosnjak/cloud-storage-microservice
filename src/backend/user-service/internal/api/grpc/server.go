package grpc

import (
	pb "proto/user"

	createuser "user-service/internal/application/user/create"
	getbyids "user-service/internal/application/user/getbyids"
	storageapp "user-service/internal/application/user/storage"
)

type Server struct {
	pb.UnimplementedUserServer
	CreateUserHandler    *createuser.Handler
	StorageHandler       *storageapp.Handler
	GetUsersByIdsHandler *getbyids.Handler
}

func NewServer(
	createUserHandler *createuser.Handler,
	storageHandler *storageapp.Handler,
	getUsersByIdsHandler *getbyids.Handler,
) *Server {
	return &Server{
		CreateUserHandler:    createUserHandler,
		StorageHandler:       storageHandler,
		GetUsersByIdsHandler: getUsersByIdsHandler,
	}
}
