package delete

import (
	"context"
	"errors"
	"fmt"

	"sharing-service/internal/application"
)

var ErrInvalidGroup = errors.New("invalid group")

type Handler struct {
	repo application.Repository
}

func NewHandler(repo application.Repository) *Handler {
	return &Handler{
		repo: repo,
	}
}

func (h *Handler) Handle(ctx context.Context, groupID string, ownerID string) error {
	if groupID == "" || ownerID == "" {
		return fmt.Errorf("delete group validation error: fields empty: %w", ErrInvalidGroup)
	}

	err := h.repo.DeleteGroup(ctx, groupID, ownerID)
	if err != nil {
		return err
	}

	return nil
}
