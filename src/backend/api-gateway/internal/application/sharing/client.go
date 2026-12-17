package sharing

import "context"

type CreateGroupInput struct {
	Name      string
	OwnerID   string
	MemberIDs []string
}

type UpdateGroupInput struct {
	ID        string
	Name      string
	OwnerID   string
	MemberIDs []string
}

type Client interface {
	CreateGroup(ctx context.Context, input CreateGroupInput) (string, error)
	UpdateGroup(ctx context.Context, input UpdateGroupInput) error
	DeleteGroup(ctx context.Context, id, ownerID string) error
}
