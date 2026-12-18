package grpc

import (
	"context"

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
