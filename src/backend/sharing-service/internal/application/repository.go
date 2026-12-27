package application

import (
	"context"

	"sharing-service/internal/domain/model"
)

type Repository interface {
	CreateGroup(ctx context.Context, group *model.Group) error
	UpdateGroup(ctx context.Context, group *model.Group) error
	DeleteGroup(ctx context.Context, groupID string, ownerID string) error
	GetAllGroupsByOwnerID(ctx context.Context, ownerID string) ([]*model.Group, error)
	GetGroupByID(ctx context.Context, groupID string) (*model.Group, error)
}
