package jetstream

import (
	"context"
	"encoding/json"
	"fmt"

	"notification-service/internal/domain/model"

	natsjetstream "github.com/nats-io/nats.go/jetstream"
)

type NotificationServiceStream struct {
	js     natsjetstream.JetStream
	stream natsjetstream.Stream
}

func NewNotificationServiceStream(
	ctx context.Context,
	js natsjetstream.JetStream,
) (*NotificationServiceStream, error) {
	stream, err := js.CreateOrUpdateStream(ctx, natsjetstream.StreamConfig{
		Name:        "NOTIFICATION_SERVICE",
		Description: "Notification service stream",
		Subjects:    []string{"notification.>"},
		Storage:     natsjetstream.FileStorage,
	})
	if err != nil {
		return nil, fmt.Errorf("natsjetstream: %w", err)
	}

	return &NotificationServiceStream{
		js:     js,
		stream: stream,
	}, nil
}

func (s *NotificationServiceStream) PublishNotifications(
	ctx context.Context,
	notification model.NotificationByUserID,
) error {
	subject := "notification.NotificationCreated"
	message, err := json.Marshal(notification)
	if err != nil {
		return fmt.Errorf("json marshal: %w", err)
	}

	if _, err := s.js.Publish(ctx, subject, message); err != nil {
		return fmt.Errorf("nats publush: %w", err)
	}

	return nil
}
