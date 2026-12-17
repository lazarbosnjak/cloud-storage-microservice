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
	var members []*model.User
	for _, member := range in.GetMembers() {
		m := &model.User{
			ID: member.GetId(),
		}
		members = append(members, m)
	}

	group := &model.Group{
		ID:   "",
		Name: in.Name,
		Owner: &model.User{
			ID: in.GetOwner().GetId(),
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
