package startup

import (
	"context"
	pb "proto/sharing"

	"sharing-service/internal/api/grpc"
	"sharing-service/internal/application/group/create"
	"sharing-service/internal/infrastructure/repository"
)

func (s *Server) newAPIServer(ctx context.Context) (pb.SharingServer, error) {
	repo, err := repository.NewNeo4JClient(ctx, s.cfg)
	if err != nil {
		return nil, err
	}

	createGroupRequest := create.NewHandler(repo)

	handlers := &grpc.Handlers{
		CreateGroup: createGroupRequest,
	}

	return grpc.NewServer(handlers), nil
}
