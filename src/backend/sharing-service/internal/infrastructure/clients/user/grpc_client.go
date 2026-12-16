package user

import (
	"errors"
	pb "proto/user"

	"sharing-service/internal/domain/model"
)

type GRPCClient struct {
	client pb.UserClient
}

func NewGRPCClient(client pb.UserClient) *GRPCClient {
	return &GRPCClient{
		client: client,
	}
}

func (c *GRPCClient) GetUsersByIds(ids []string) ([]*model.User, error) {
	// TODO: Add grpc call

	return nil, errors.New("GetUsersByIds not implemented")
}
