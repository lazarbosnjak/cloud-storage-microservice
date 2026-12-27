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

func (c *GRPCClient) GetAllGroupsByOwnerID(
	ctx context.Context,
	ownerID string,
) ([]*appsharing.Group, error) {
	reply, err := c.client.GetAllGroupsByOwnerId(ctx, &sharingPb.GetAllGroupsByOwnerIdRequest{
		OwnerId: ownerID,
	})
	if err != nil {
		c.logger.Error("get all groups by owner id failed", "err", err)
		return nil, err
	}

	groups := make([]*appsharing.Group, 0, len(reply.GetGroups()))
	for _, g := range reply.GetGroups() {
		groups = append(groups, fromPbGroup(g))
	}

	return groups, nil
}

func (c *GRPCClient) GetGroupByID(
	ctx context.Context,
	id string,
) (*appsharing.Group, error) {
	reply, err := c.client.GetGroupById(ctx, &sharingPb.GetGroupByIdRequest{
		GroupId: id,
	})
	if err != nil {
		c.logger.Error("get group by id failed", "err", err)
		return nil, err
	}

	return fromPbGroup(reply.GetGroup()), nil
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

func fromPbUser(u *sharingPb.User) appsharing.GroupUser {
	return appsharing.GroupUser{
		ID:   u.GetId(),
		Name: u.GetName(),
	}
}

func fromPbGroup(g *sharingPb.Group) *appsharing.Group {
	members := make([]appsharing.GroupUser, 0, len(g.GetMembers()))
	for _, m := range g.GetMembers() {
		members = append(members, fromPbUser(m))
	}

	return &appsharing.Group{
		ID:      g.GetId(),
		Name:    g.GetName(),
		Owner:   fromPbUser(g.GetOwner()),
		Members: members,
	}
}
