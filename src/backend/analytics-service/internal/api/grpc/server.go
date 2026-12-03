package grpc

import (
	"context"
	"time"

	pb "proto/analytics"
)

type Server struct {
	pb.UnimplementedAnalyticsServer
}

func NewServer() *Server {
	return &Server{}
}

func (s *Server) Ping(_ context.Context, _ *pb.PingRequest) (*pb.PingReply, error) {
	time.Sleep(time.Second * 5)

	return &pb.PingReply{Message: "hello from analytics-service"}, nil
}
