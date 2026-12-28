package notification

import (
	"context"

	"notification-service/internal/domain/model"
)

type NotificationPublisher interface {
	Publish(context.Context, model.NotificationByUserID) error
}
