package startup

import (
	"context"
	pb "proto/sharing"
	userpb "proto/user"

	"sharing-service/internal/api/grpc"
	"sharing-service/internal/application/group/create"
	groupdelete "sharing-service/internal/application/group/delete"
	groupgetallbyownerid "sharing-service/internal/application/group/getallbyownerid"
	groupgetbyid "sharing-service/internal/application/group/getbyid"
	"sharing-service/internal/application/group/update"
	"sharing-service/internal/infrastructure/clients/user"
	"sharing-service/internal/infrastructure/repository"
)

func (s *Server) newAPIServer(ctx context.Context, conns *serviceConns) (pb.SharingServer, error) {
	repo, err := repository.NewNeo4JClient(ctx, s.cfg)
	if err != nil {
		return nil, err
	}

	userClient := user.NewGRPCClient(userpb.NewUserClient(conns.user))

	createGroupRequest := create.NewHandler(repo, userClient)
	updateGroupRequest := update.NewHandler(repo, userClient)
	deleteGroupRequest := groupdelete.NewHandler(repo)
	getAllGroupsByOwnerID := groupgetallbyownerid.NewHandler(repo)
	getGroupByID := groupgetbyid.NewHandler(repo)

	handlers := &grpc.Handlers{
		CreateGroup:           createGroupRequest,
		UpdateGroup:           updateGroupRequest,
		DeleteGroup:           deleteGroupRequest,
		GetAllGroupsByOwnerID: getAllGroupsByOwnerID,
		GetGroupByID:          getGroupByID,
	}

	return grpc.NewServer(handlers), nil
}
