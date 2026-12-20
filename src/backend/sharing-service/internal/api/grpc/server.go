package grpc

import (
	"context"
	"time"

	groupcreate "sharing-service/internal/application/group/create"
	groupdelete "sharing-service/internal/application/group/delete"
	groupgetallbyownerid "sharing-service/internal/application/group/getallbyownerid"
	groupgetbyid "sharing-service/internal/application/group/getbyid"
	groupupdate "sharing-service/internal/application/group/update"

	pb "proto/sharing"
)

type Server struct {
	pb.UnimplementedSharingServer

	Handlers *Handlers
}

type Handlers struct {
	CreateGroup           *groupcreate.Handler
	UpdateGroup           *groupupdate.Handler
	DeleteGroup           *groupdelete.Handler
	GetAllGroupsByOwnerID *groupgetallbyownerid.Handler
	GetGroupByID          *groupgetbyid.Handler
}

func NewServer(handlers *Handlers) *Server {
	return &Server{
		Handlers: handlers,
	}
}

func (s *Server) Ping(_ context.Context, _ *pb.PingRequest) (*pb.PingReply, error) {
	time.Sleep(time.Second * 5)

	return &pb.PingReply{Message: "hello from sharing-service"}, nil
}
