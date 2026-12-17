package create

import (
	"context"
	"fmt"

	"sharing-service/internal/application"
	"sharing-service/internal/domain/model"
)

type Handler struct {
	repo       application.Repository
	userClient application.UserClient
}

func NewHandler(
	repo application.Repository,
	userClient application.UserClient,
) *Handler {
	return &Handler{
		repo:       repo,
		userClient: userClient,
	}
}

func (h *Handler) Handle(ctx context.Context, group *model.Group) error {
	if err := validateGroup(group); err != nil {
		return err
	}

	ids := exctractUserIdsFromGroup(group)
	users, err := h.userClient.GetUsersByIds(ctx, ids)
	if err != nil {
		return err
	}

	if err := populateNames(group, users); err != nil {
		return err
	}

	err = h.repo.CreateGroup(ctx, group)
	if err != nil {
		return err
	}

	return nil
}

func validateGroup(group *model.Group) error {
	if group == nil {
		return fmt.Errorf("create group validtion error: group is nil")
	}

	if group.Owner == nil {
		return fmt.Errorf("create group validtion error: owner is nil")
	}

	if group.Name == "" || group.Owner.ID == "" {
		return fmt.Errorf("create group validtion error: fields empty")
	}

	for _, member := range group.Members {
		if member == nil || member.ID == "" {
			return fmt.Errorf("create group validtion error: fields empty")
		}
	}

	return nil
}

func exctractUserIdsFromGroup(group *model.Group) []string {
	var ids []string

	ids = append(ids, group.Owner.ID)
	for _, member := range group.Members {
		ids = append(ids, member.ID)
	}

	return ids
}

func populateNames(group *model.Group, users []*model.User) error {
	usersByID := make(map[string]*model.User, len(users))
	for _, user := range users {
		usersByID[user.ID] = user
	}

	owner, ok := usersByID[group.Owner.ID]
	if !ok {
		return fmt.Errorf("user with this ID doesnt exist: %s", group.Owner.ID)
	}
	group.Owner.Name = owner.Name

	existingMembers := make([]*model.User, 0, len(group.Members))
	for _, member := range group.Members {
		user, ok := usersByID[member.ID]
		if !ok {
			continue
		}

		member.Name = user.Name
		existingMembers = append(existingMembers, member)
	}
	group.Members = existingMembers

	return nil
}
