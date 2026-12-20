package sharing

import (
	"context"
	"errors"
)

// ErrGroupNotFound is returned when a group does not exist or the caller
// is neither its owner nor one of its members.
var ErrGroupNotFound = errors.New("group not found")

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

type GroupUser struct {
	ID   string
	Name string
}

type Group struct {
	ID      string
	Name    string
	Owner   GroupUser
	Members []GroupUser
}

// HasAccess reports whether userID is the group's owner or one of its members.
func (g *Group) HasAccess(userID string) bool {
	if g.Owner.ID == userID {
		return true
	}
	for _, m := range g.Members {
		if m.ID == userID {
			return true
		}
	}
	return false
}

type Client interface {
	CreateGroup(ctx context.Context, input CreateGroupInput) (string, error)
	GetAllGroupsByOwnerID(ctx context.Context, ownerID string) ([]*Group, error)
	GetGroupByID(ctx context.Context, id string) (*Group, error)
	UpdateGroup(ctx context.Context, input UpdateGroupInput) error
	DeleteGroup(ctx context.Context, id, ownerID string) error
}
