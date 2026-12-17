package update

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

	if len(group.Members) > 0 {
		ids := extractMemberIds(group)
		users, err := h.userClient.GetUsersByIds(ctx, ids)
		if err != nil {
			return err
		}

		if err := populateMembers(group, users); err != nil {
			return err
		}
	}

	err := h.repo.UpdateGroup(ctx, group)
	if err != nil {
		return err
	}

	return nil
}

func validateGroup(group *model.Group) error {
	if group == nil {
		return fmt.Errorf("update group validation error: group is nil: %w", ErrInvalidGroup)
	}

	if group.Owner == nil {
		return fmt.Errorf("update group validation error: owner is nil: %w", ErrInvalidGroup)
	}

	if group.ID == "" || group.Name == "" || group.Owner.ID == "" {
		return fmt.Errorf("update group validation error: fields empty: %w", ErrInvalidGroup)
	}

	for _, member := range group.Members {
		if member == nil || member.ID == "" {
			return fmt.Errorf("update group validation error: fields empty: %w", ErrInvalidGroup)
		}
	}

	return nil
}

func extractMemberIds(group *model.Group) []string {
	ids := make([]string, 0, len(group.Members))
	for _, member := range group.Members {
		ids = append(ids, member.ID)
	}

	return ids
}

func populateMembers(group *model.Group, users []*model.User) error {
	usersByID := make(map[string]*model.User, len(users))
	for _, user := range users {
		usersByID[user.ID] = user
	}

	var missing []string
	seen := make(map[string]struct{}, len(group.Members))
	uniqueMembers := make([]*model.User, 0, len(group.Members))
	for _, member := range group.Members {
		if _, ok := seen[member.ID]; ok {
			continue
		}
		seen[member.ID] = struct{}{}

		user, ok := usersByID[member.ID]
		if !ok {
			missing = append(missing, member.ID)
			continue
		}

		member.Name = user.Name
		uniqueMembers = append(uniqueMembers, member)
	}

	if len(missing) > 0 {
		return fmt.Errorf("%w: %s", model.ErrUserNotFound, strings.Join(missing, ", "))
	}

	group.Members = uniqueMembers

	return nil
}
