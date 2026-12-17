package create

import (
	"context"
	"testing"

	"sharing-service/internal/domain/model"
)

type mockRepository struct {
	group *model.Group
	calls int
}

func (r *mockRepository) CreateGroup(
	ctx context.Context,
	group *model.Group,
) error {
	r.group = group
	r.calls++

	return nil
}

type mockUserClient struct {
	users []*model.User
}

func (c *mockUserClient) GetUsersByIds(
	ctx context.Context,
	ids []string,
) ([]*model.User, error) {
	return c.users, nil
}

func TestHandleKeepsOnlyExistingMembers(t *testing.T) {
	repository := &mockRepository{}
	userClient := &mockUserClient{
		users: []*model.User{
			{ID: "owner", Name: "Owner Name"},
			{ID: "member-1", Name: "Member One"},
			{ID: "member-3", Name: "Member Three"},
		},
	}

	handler := NewHandler(repository, userClient)

	group := &model.Group{
		Name:  "group",
		Owner: &model.User{ID: "owner"},
		Members: []*model.User{
			{ID: "member-1"},
			{ID: "member-2"},
			{ID: "member-3"},
		},
	}

	if err := handler.Handle(context.Background(), group); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if repository.calls != 1 {
		t.Fatalf("expected repository to be called once, got %d", repository.calls)
	}

	saved := repository.group

	if saved.Owner.Name != "Owner Name" {
		t.Errorf("unexpected owner name: %s", saved.Owner.Name)
	}

	if len(saved.Members) != 2 {
		t.Fatalf("expected 2 members, got %d", len(saved.Members))
	}

	expected := []model.User{
		{ID: "member-1", Name: "Member One"},
		{ID: "member-3", Name: "Member Three"},
	}

	for i, member := range saved.Members {
		if *member != expected[i] {
			t.Errorf("unexpected member at %d: %+v", i, *member)
		}
	}
}

func TestHandleOwnerNotFound(t *testing.T) {
	repository := &mockRepository{}
	userClient := &mockUserClient{
		users: []*model.User{
			{ID: "member-1", Name: "Member One"},
		},
	}

	handler := NewHandler(repository, userClient)

	group := &model.Group{
		Name:    "group",
		Owner:   &model.User{ID: "owner"},
		Members: []*model.User{{ID: "member-1"}},
	}

	if err := handler.Handle(context.Background(), group); err == nil {
		t.Fatal("expected error for missing owner")
	}

	if repository.calls != 0 {
		t.Errorf("repository should not be called")
	}
}
