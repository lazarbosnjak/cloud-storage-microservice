package grpc

import (
	"context"
	pb "proto/user"

	"user-service/internal/application/user/ping"
)

func (s *Server) Ping(ctx context.Context, in *pb.PingRequest) (*pb.PingReply, error) {
	// FIXME: move handler creation to a different file
	handler := ping.NewHandler()
	message := handler.Handle(ctx)

	// // Used for testing purposes
	// time.Sleep(20 * time.Second)

	reply := &pb.PingReply{
		Message: message,
	}

	return reply, nil
}
