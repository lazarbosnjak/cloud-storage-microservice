package create

import (
	"context"
	"fmt"

	"sharing-service/internal/application"
	"sharing-service/internal/domain/model"
)

type Handler struct {
	repo application.Repository
}

func NewHandler(repo application.Repository) *Handler {
	return &Handler{
		repo: repo,
	}
}

func (h *Handler) Handle(ctx context.Context, group *model.Group) error {
	if err := validateGroup(group); err != nil {
		return err
	}

	err := h.repo.CreateGroup(ctx, group)
	if err != nil {
		return err
	}

	return nil
}

func validateGroup(group *model.Group) error {
	if group.Name == "" ||
		group.Owner.ID == "" ||
		group.Owner.Name == "" {

		return fmt.Errorf("create group validtion error: fields empty")
	}

	for _, member := range group.Members {
		if member.ID == "" || member.Name == "" {
			return fmt.Errorf("create group validtion error: fields empty")
		}
	}

	return nil
}
