package startup

import (
	"context"
	"fmt"
	"log/slog"

	"notification-service/internal/api/jetstream"
	"notification-service/internal/application/notification"
)

func (s *Server) startJetStream(
	ctx context.Context,
	notifRepo notification.Repository,
) (closeAndStop func(), err error) {
	// TEST: NATS
	go func() {
		if err := jetstream.PublishMockData(s.cfg, ctx); err != nil {
			slog.Info("ermm errro", "error", err)
		}
	}()

	closeAndStop, err = jetstream.InitializeJetStream(ctx, s.cfg, notifRepo)
	if err != nil {
		return nil, fmt.Errorf("initialize jetstream: %w", err)
	}

	return closeAndStop, nil
}
