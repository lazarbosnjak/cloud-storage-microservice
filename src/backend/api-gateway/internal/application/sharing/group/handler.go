package group

import (
	"context"

	appsharing "api-gateway/internal/application/sharing"
)

type Handler struct {
	client appsharing.Client
}

func NewHandler(client appsharing.Client) *Handler {
	return &Handler{
		client: client,
	}
}

func (h *Handler) CreateGroup(
	ctx context.Context,
	input appsharing.CreateGroupInput,
) (string, error) {
	return h.client.CreateGroup(ctx, input)
}

func (h *Handler) GetAllGroups(
	ctx context.Context,
	ownerID string,
) ([]*appsharing.Group, error) {
	return h.client.GetAllGroupsByOwnerID(ctx, ownerID)
}

func (h *Handler) GetGroup(
	ctx context.Context,
	id, userID string,
) (*appsharing.Group, error) {
	group, err := h.client.GetGroupByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if !group.HasAccess(userID) {
		return nil, appsharing.ErrGroupNotFound
	}

	return group, nil
}

func (h *Handler) UpdateGroup(
	ctx context.Context,
	input appsharing.UpdateGroupInput,
) error {
	return h.client.UpdateGroup(ctx, input)
}

func (h *Handler) DeleteGroup(
	ctx context.Context,
	id, ownerID string,
) error {
	return h.client.DeleteGroup(ctx, id, ownerID)
}
