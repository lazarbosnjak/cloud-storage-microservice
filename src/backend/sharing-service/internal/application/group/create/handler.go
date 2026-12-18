package create

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"sharing-service/internal/application"
	"sharing-service/internal/domain/model"
)

var ErrInvalidGroup = errors.New("invalid group")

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
		return fmt.Errorf("create group validation error: group is nil: %w", ErrInvalidGroup)
	}

	if group.Owner == nil {
		return fmt.Errorf("create group validation error: owner is nil: %w", ErrInvalidGroup)
	}

	if group.Name == "" || group.Owner.ID == "" {
		return fmt.Errorf("create group validation error: fields empty: %w", ErrInvalidGroup)
	}

	for _, member := range group.Members {
		if member == nil || member.ID == "" {
			return fmt.Errorf("create group validation error: fields empty: %w", ErrInvalidGroup)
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

// populateNames fills in the names of the owner and members. Every one of
// them must exist in the user service, otherwise ErrUserNotFound is returned
// listing the IDs that are missing.
func populateNames(group *model.Group, users []*model.User) error {
	usersByID := make(map[string]*model.User, len(users))
	for _, user := range users {
		usersByID[user.ID] = user
	}

	var missing []string
	seen := make(map[string]struct{})
	resolve := func(target *model.User) {
		user, ok := usersByID[target.ID]
		if ok {
			target.Name = user.Name
			return
		}

		if _, ok := seen[target.ID]; !ok {
			seen[target.ID] = struct{}{}
			missing = append(missing, target.ID)
		}
	}

	resolve(group.Owner)
	for _, member := range group.Members {
		resolve(member)
	}

	if len(missing) > 0 {
		return fmt.Errorf("%w: %s", model.ErrUserNotFound, strings.Join(missing, ", "))
	}

	return nil
}
