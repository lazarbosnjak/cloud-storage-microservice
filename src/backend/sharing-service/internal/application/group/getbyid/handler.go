package getbyid

import (
	"context"
	"errors"
	"fmt"

	"sharing-service/internal/application"
	"sharing-service/internal/domain/model"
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

func (h *Handler) Handle(
	ctx context.Context,
	groupID string,
) (*model.Group, error) {
	if groupID == "" {
		return nil, fmt.Errorf("get group by id validation error: group id empty: %w", ErrInvalidGroup)
	}

	return h.repo.GetGroupByID(ctx, groupID)
}
