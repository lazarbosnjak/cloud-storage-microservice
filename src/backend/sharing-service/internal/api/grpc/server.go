package grpc

import (
	"context"
	"time"

	pb "proto/sharing"
)

type Server struct {
	pb.UnimplementedSharingServer
}

func NewServer() *Server {
	return &Server{}
}

func (s *Server) Ping(_ context.Context, _ *pb.PingRequest) (*pb.PingReply, error) {
	time.Sleep(time.Second * 5)

	return &pb.PingReply{Message: "hello from sharing-service"}, nil
}
