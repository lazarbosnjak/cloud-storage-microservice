package application

import (
	"context"

	"sharing-service/internal/domain/model"
)

type UserClient interface {
	GetUsersByIds(ctx context.Context, ids []string) ([]*model.User, error)
}
