package sharing

import (
	"context"
	"log/slog"

	appsharing "api-gateway/internal/application/sharing"
	sharingPb "proto/sharing"
)

type GRPCClient struct {
	client sharingPb.SharingClient
	logger *slog.Logger
}

func NewGRPCClient(client sharingPb.SharingClient, logger *slog.Logger) *GRPCClient {
	return &GRPCClient{
		client: client,
		logger: logger,
	}
}

func (c *GRPCClient) CreateGroup(
	ctx context.Context,
	input appsharing.CreateGroupInput,
) (string, error) {
	reply, err := c.client.CreateGroup(ctx, &sharingPb.CreateGroupRequest{
		Name:    input.Name,
		Owner:   &sharingPb.User{Id: input.OwnerID},
		Members: toPbUsers(input.MemberIDs),
	})
	if err != nil {
		c.logger.Error("create group failed", "err", err)
		return "", err
	}

	return reply.GetGroupId(), nil
}

func (c *GRPCClient) UpdateGroup(
	ctx context.Context,
	input appsharing.UpdateGroupInput,
) error {
	_, err := c.client.UpdateGroup(ctx, &sharingPb.UpdateGroupRequest{
		GroupId: input.ID,
		Name:    input.Name,
		Owner:   &sharingPb.User{Id: input.OwnerID},
		Members: toPbUsers(input.MemberIDs),
	})
	if err != nil {
		c.logger.Error("update group failed", "err", err)
		return err
	}

	return nil
}

func (c *GRPCClient) DeleteGroup(
	ctx context.Context,
	id, ownerID string,
) error {
	_, err := c.client.DeleteGroup(ctx, &sharingPb.DeleteGroupRequest{
		GroupId: id,
		Owner:   &sharingPb.User{Id: ownerID},
	})
	if err != nil {
		c.logger.Error("delete group failed", "err", err)
		return err
	}

	return nil
}

func toPbUsers(ids []string) []*sharingPb.User {
	users := make([]*sharingPb.User, 0, len(ids))
	for _, id := range ids {
		users = append(users, &sharingPb.User{Id: id})
	}

	return users
}
