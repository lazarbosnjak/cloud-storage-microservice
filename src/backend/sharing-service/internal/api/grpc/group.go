package grpc

import (
	"context"
	pb "proto/sharing"

	"sharing-service/internal/domain/model"
)

func (s *Server) CreateGroup(
	ctx context.Context,
	in *pb.CreateGroupRequest,
) (*pb.CreateGroupResponse, error) {
	var members []model.User
	for _, member := range in.Members {
		m := model.User{
			ID:   member.Id,
			Name: member.Name,
		}
		members = append(members, m)
	}

	group := &model.Group{
		ID:   "",
		Name: in.Name,
		Owner: model.User{
			ID:   in.Owner.Id,
			Name: in.Owner.Name,
		},
		Members: members,
	}

	err := s.Handlers.CreateGroup.Handle(ctx, group)
	if err != nil {
		return nil, err
	}

	return &pb.CreateGroupResponse{
		GroupId: group.ID,
	}, nil
}
