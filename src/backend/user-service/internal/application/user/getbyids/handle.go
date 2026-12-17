package getbyids

import (
	"context"
	"errors"
	"strings"

	"user-service/internal/domain"
)

var ErrInvalidUserIDs = errors.New("invalid user IDs")

type Repository interface {
	GetUsersByIds(
		context.Context,
		[]string,
	) ([]domain.User, error)
}

type Handler struct {
	repository Repository
}

func NewHandler(repository Repository) *Handler {
	return &Handler{
		repository: repository,
	}
}

func (h *Handler) GetUsersByIds(
	ctx context.Context,
	userIDs []string,
) ([]domain.User, error) {
	ids := normalizeUserIDs(userIDs)

	if len(ids) == 0 {
		return nil, ErrInvalidUserIDs
	}

	return h.repository.GetUsersByIds(ctx, ids)
}

func normalizeUserIDs(userIDs []string) []string {
	seen := make(map[string]struct{}, len(userIDs))
	ids := make([]string, 0, len(userIDs))

	for _, id := range userIDs {
		id = strings.TrimSpace(id)

		if id == "" {
			continue
		}

		if _, ok := seen[id]; ok {
			continue
		}

		seen[id] = struct{}{}
		ids = append(ids, id)
	}

	return ids
}
