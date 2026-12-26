package create

import (
	"context"
	"errors"
	"fmt"

	"notification-service/internal/application/notification"
	"notification-service/internal/domain/model"

	"github.com/gocql/gocql"
)

var ErrInvalidNotification = errors.New("invalid notification")

type Handler struct {
	repo notification.Repository
}

func NewHandler(repo notification.Repository) *Handler {
	return &Handler{
		repo: repo,
	}
}

// Command holds the caller-provided fields of model.NotificationByUserID.
// NotificationID is generated on insert and EventType is derived from Payload.
type Command struct {
	UserID  gocql.UUID
	Payload model.Payload
}

// Handle stores the notification and returns it with its generated ID.
func (h *Handler) Handle(ctx context.Context, cmd Command) (*model.NotificationByUserID, error) {
	if cmd.UserID == (gocql.UUID{}) {
		return nil, fmt.Errorf("%w: user id is empty", ErrInvalidNotification)
	}
	if cmd.Payload == nil {
		return nil, fmt.Errorf("%w: payload is nil", ErrInvalidNotification)
	}

	notificationID, err := h.repo.InsertNotificationsByUserID(ctx, cmd.UserID, cmd.Payload)
	if err != nil {
		return nil, fmt.Errorf("insert notification: %w", err)
	}

	return &model.NotificationByUserID{
		UserID:         cmd.UserID,
		NotificationID: notificationID,
		EventType:      cmd.Payload.EventType(),
		Payload:        cmd.Payload,
	}, nil
}
