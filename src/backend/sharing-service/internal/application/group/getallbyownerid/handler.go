package getallbyownerid

import (
	"context"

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

func (h *Handler) Handle(
	ctx context.Context,
	ownerID string,
) ([]*model.Group, error) {
	return h.repo.GetAllGroupsByOwnerID(ctx, ownerID)
}
