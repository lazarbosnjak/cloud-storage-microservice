package grpc

import (
	"context"
	"errors"

	pb "proto/user"
	getbyids "user-service/internal/application/user/getbyids"
	"user-service/internal/domain"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Server) GetUsersByIds(
	ctx context.Context,
	in *pb.GetUsersByIdsRequest,
) (*pb.GetUsersByIdsReply, error) {
	users, err := s.GetUsersByIdsHandler.GetUsersByIds(
		ctx,
		in.GetUserIds(),
	)
	if err != nil {
		return nil, getUsersByIdsError(err)
	}

	return toGetUsersByIdsReply(users), nil
}

func toGetUsersByIdsReply(users []domain.User) *pb.GetUsersByIdsReply {
	models := make([]*pb.UserModel, 0, len(users))

	for _, user := range users {
		models = append(models, &pb.UserModel{
			Id:        user.ID,
			Email:     user.Email,
			FirstName: user.FirstName,
			LastName:  user.LastName,
		})
	}

	return &pb.GetUsersByIdsReply{
		Users: models,
	}
}

func getUsersByIdsError(err error) error {
	switch {
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "request canceled")

	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "request deadline exceeded")

	case errors.Is(err, getbyids.ErrInvalidUserIDs):
		return status.Error(codes.InvalidArgument, "invalid user IDs")

	default:
		return status.Error(codes.Internal, "get users by ids failed")
	}
}
