package grpc

import (
	"context"
	"errors"
	pb "proto/sharing"

	groupcreate "sharing-service/internal/application/group/create"
	groupdelete "sharing-service/internal/application/group/delete"
	groupgetbyid "sharing-service/internal/application/group/getbyid"
	groupupdate "sharing-service/internal/application/group/update"
	"sharing-service/internal/domain/model"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Server) GetAllGroupsByOwnerId(
	ctx context.Context,
	in *pb.GetAllGroupsByOwnerIdRequest,
) (*pb.GetAllGroupsByOwnerIdResponse, error) {
	groups, err := s.Handlers.GetAllGroupsByOwnerID.Handle(ctx, in.GetOwnerId())
	if err != nil {
		return nil, err
	}

	response := make([]*pb.Group, 0, len(groups))
	for _, group := range groups {
		pbGroup := toPbGroup(group)
		response = append(response, pbGroup)
	}

	return &pb.GetAllGroupsByOwnerIdResponse{
		Groups: response,
	}, nil
}

func (s *Server) GetGroupById(
	ctx context.Context,
	in *pb.GetGroupByIdRequest,
) (*pb.GetGroupByIdResponse, error) {
	group, err := s.Handlers.GetGroupByID.Handle(ctx, in.GetGroupId())
	if err != nil {
		return nil, getGroupByIDError(err)
	}

	return &pb.GetGroupByIdResponse{
		Group: toPbGroup(group),
	}, nil
}

func getGroupByIDError(err error) error {
	switch {
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "request canceled")

	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "request deadline exceeded")

	case errors.Is(err, groupgetbyid.ErrInvalidGroup):
		return status.Error(codes.InvalidArgument, "invalid group")

	case errors.Is(err, model.ErrGroupNotFound):
		return status.Error(codes.NotFound, "group not found")

	default:
		return status.Error(codes.Internal, "get group by id failed")
	}
}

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
		return nil, createGroupError(err)
	}

	return &pb.CreateGroupResponse{
		GroupId: group.ID,
	}, nil
}

func createGroupError(err error) error {
	switch {
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "request canceled")

	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "request deadline exceeded")

	case errors.Is(err, groupcreate.ErrInvalidGroup):
		return status.Error(codes.InvalidArgument, "invalid group")

	case errors.Is(err, model.ErrUserNotFound):
		return status.Error(codes.InvalidArgument, err.Error())

	default:
		return status.Error(codes.Internal, "create group failed")
	}
}

func (s *Server) UpdateGroup(
	ctx context.Context,
	in *pb.UpdateGroupRequest,
) (*pb.UpdateGroupResponse, error) {
	var members []*model.User
	for _, member := range in.GetMembers() {
		m := &model.User{
			ID: member.GetId(),
		}
		members = append(members, m)
	}

	group := &model.Group{
		ID:   in.GetGroupId(),
		Name: in.GetName(),
		Owner: &model.User{
			ID: in.GetOwner().GetId(),
		},
		Members: members,
	}

	err := s.Handlers.UpdateGroup.Handle(ctx, group)
	if err != nil {
		return nil, updateGroupError(err)
	}

	return &pb.UpdateGroupResponse{}, nil
}

func updateGroupError(err error) error {
	switch {
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "request canceled")

	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "request deadline exceeded")

	case errors.Is(err, groupupdate.ErrInvalidGroup):
		return status.Error(codes.InvalidArgument, "invalid group")

	case errors.Is(err, model.ErrUserNotFound):
		return status.Error(codes.InvalidArgument, err.Error())

	case errors.Is(err, model.ErrGroupNotFound):
		return status.Error(codes.NotFound, "group not found")

	default:
		return status.Error(codes.Internal, "update group failed")
	}
}

func (s *Server) DeleteGroup(
	ctx context.Context,
	in *pb.DeleteGroupRequest,
) (*pb.DeleteGroupResponse, error) {
	err := s.Handlers.DeleteGroup.Handle(
		ctx,
		in.GetGroupId(),
		in.GetOwner().GetId(),
	)
	if err != nil {
		return nil, deleteGroupError(err)
	}

	return &pb.DeleteGroupResponse{}, nil
}

func deleteGroupError(err error) error {
	switch {
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "request canceled")

	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "request deadline exceeded")

	case errors.Is(err, groupdelete.ErrInvalidGroup):
		return status.Error(codes.InvalidArgument, "invalid group")

	case errors.Is(err, model.ErrGroupNotFound):
		return status.Error(codes.NotFound, "group not found")

	default:
		return status.Error(codes.Internal, "delete group failed")
	}
}

func toPbGroup(modelGroup *model.Group) *pb.Group {
	members := make([]*pb.User, 0, len(modelGroup.Members))
	for _, member := range modelGroup.Members {
		m := &pb.User{
			Id:   member.ID,
			Name: member.Name,
		}
		members = append(members, m)
	}

	return &pb.Group{
		Id:   modelGroup.ID,
		Name: modelGroup.Name,
		Owner: &pb.User{
			Id:   modelGroup.Owner.ID,
			Name: modelGroup.Owner.Name,
		},
		Members: members,
	}
}
