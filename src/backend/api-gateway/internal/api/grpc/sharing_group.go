package grpc

import (
	"context"
	"errors"

	pb "proto/api-gateway"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	appsharing "api-gateway/internal/application/sharing"
)

func (s *Server) CreateGroup(
	ctx context.Context,
	req *pb.GatewayCreateGroupRequest,
) (*pb.GatewayCreatedGroupReply, error) {
	ownerID, err := ownerIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	if req == nil || req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "group name is required")
	}

	id, err := s.Handlers.GroupHandler.CreateGroup(ctx, appsharing.CreateGroupInput{
		Name:      req.GetName(),
		OwnerID:   ownerID,
		MemberIDs: req.GetMemberIds(),
	})
	if err != nil {
		return nil, err
	}

	return &pb.GatewayCreatedGroupReply{
		Id: id,
	}, nil
}

func (s *Server) GetAllGroups(
	ctx context.Context,
	_ *pb.GatewayGetAllGroupsRequest,
) (*pb.GatewayGroupsReply, error) {
	ownerID, err := ownerIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	groups, err := s.Handlers.GroupHandler.GetAllGroups(ctx, ownerID)
	if err != nil {
		return nil, err
	}

	reply := &pb.GatewayGroupsReply{
		Groups: make([]*pb.GatewayGroupReply, 0, len(groups)),
	}
	for _, g := range groups {
		reply.Groups = append(reply.Groups, toGatewayGroupReply(g))
	}

	return reply, nil
}

func (s *Server) GetGroup(
	ctx context.Context,
	req *pb.GatewayGetGroupRequest,
) (*pb.GatewayGroupReply, error) {
	userID, err := ownerIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	if req == nil || req.GetId() == "" {
		return nil, status.Error(codes.InvalidArgument, "group id is required")
	}

	group, err := s.Handlers.GroupHandler.GetGroup(ctx, req.GetId(), userID)
	if err != nil {
		if errors.Is(err, appsharing.ErrGroupNotFound) {
			return nil, status.Error(codes.NotFound, "group not found")
		}
		return nil, err
	}

	return toGatewayGroupReply(group), nil
}

func (s *Server) UpdateGroup(
	ctx context.Context,
	req *pb.GatewayUpdateGroupRequest,
) (*pb.GatewayEmptyReply, error) {
	ownerID, err := ownerIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	if req == nil || req.GetId() == "" || req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "group id and name are required")
	}

	if err := s.Handlers.GroupHandler.UpdateGroup(ctx, appsharing.UpdateGroupInput{
		ID:        req.GetId(),
		Name:      req.GetName(),
		OwnerID:   ownerID,
		MemberIDs: req.GetMemberIds(),
	}); err != nil {
		return nil, err
	}

	return &pb.GatewayEmptyReply{}, nil
}

func (s *Server) DeleteGroup(
	ctx context.Context,
	req *pb.GatewayDeleteGroupRequest,
) (*pb.GatewayEmptyReply, error) {
	ownerID, err := ownerIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	if req == nil || req.GetId() == "" {
		return nil, status.Error(codes.InvalidArgument, "group id is required")
	}

	if err := s.Handlers.GroupHandler.DeleteGroup(
		ctx, req.GetId(), ownerID,
	); err != nil {
		return nil, err
	}

	return &pb.GatewayEmptyReply{}, nil
}

func toGatewayGroupUser(u appsharing.GroupUser) *pb.GatewayGroupUser {
	return &pb.GatewayGroupUser{
		Id:   u.ID,
		Name: u.Name,
	}
}

func toGatewayGroupReply(g *appsharing.Group) *pb.GatewayGroupReply {
	members := make([]*pb.GatewayGroupUser, 0, len(g.Members))
	for _, m := range g.Members {
		members = append(members, toGatewayGroupUser(m))
	}

	return &pb.GatewayGroupReply{
		Id:      g.ID,
		Name:    g.Name,
		Owner:   toGatewayGroupUser(g.Owner),
		Members: members,
	}
}
