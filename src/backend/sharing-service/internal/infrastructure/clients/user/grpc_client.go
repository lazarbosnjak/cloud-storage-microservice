package user

import (
	"context"
	"fmt"
	"log/slog"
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

func (c *GRPCClient) GetUsersByIds(ctx context.Context, ids []string) ([]*model.User, error) {
	req := &pb.GetUsersByIdsRequest{
		UserIds: ids,
	}

	res, err := c.client.GetUsersByIds(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("UserClient.GetUsersByIds: %w", err)
	}

	usersResponse := res.GetUsers()

	var users []*model.User
	for _, user := range usersResponse {
		users = append(users, &model.User{
			ID:   user.Id,
			Name: fmt.Sprintf("%s %s", user.FirstName, user.LastName),
		})
	}

	slog.Info("grpc_client", "users", users)

	return users, nil
}
