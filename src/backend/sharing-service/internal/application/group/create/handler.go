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
	users, err := h.userClient.GetUsersByIds(ids)
	if err != nil {
		return err
	}
	populateNames(group, users)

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

	if group.Name == "" || group.Owner.ID == "" {
		return fmt.Errorf("create group validtion error: fields empty")
	}

	for _, member := range group.Members {
		if member.ID == "" {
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

func populateNames(group *model.Group, users []*model.User) {
OuterLoop:
	for _, user := range users {
		if user.ID != group.Owner.ID {
			for _, member := range group.Members {
				if user.ID == member.ID {
					member.Name = user.Name
					continue OuterLoop
				}
			}
		} else {
			group.Owner.Name = user.Name
		}
	}
}
