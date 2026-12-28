package jetstream

import (
	"common/tlsconfig"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"notification-service/internal/application/notification"
	"notification-service/internal/application/notification/create"
	"notification-service/internal/startup/config"

	"github.com/nats-io/nats.go"
	natsjetstream "github.com/nats-io/nats.go/jetstream"
)

func InitializeJetStream(
	ctx context.Context,
	cfg *config.Config,
	notifRepo notification.Repository,
) (closeAndStop func(), err error) {
	closeAndStop = func() {}

	natsURL := cfg.NatsAddr
	tls, err := tlsconfig.ClientConfig(tlsconfig.Files(cfg.TLSConfigFiles))
	if err != nil {
		return closeAndStop, fmt.Errorf("tlsconfig#ServerConfig fetch: %w", err)
	}
	nc, err := nats.Connect(natsURL, nats.Secure(tls))
	if err != nil {
		return closeAndStop, fmt.Errorf("nats connect %s: %w", natsURL, err)
	}
	closeAndStop = func() {
		nc.Close()
	}

	js, err := natsjetstream.New(nc)
	if err != nil {
		return closeAndStop, fmt.Errorf("new jetstream: %w", err)
	}

	notificationStream, err := NewNotificationServiceStream(ctx, js)
	if err != nil {
		return closeAndStop, err
	}

	createHandler := create.NewHandler(notifRepo, notificationStream)

	stream, err := NewSharingServiceStream(ctx, js, createHandler)
	if err != nil {
		return closeAndStop, err
	}

	stop, err := stream.ConsumeAll(ctx)
	if err != nil {
		return closeAndStop, err
	}

	closeAndStop = func() {
		stop()
		nc.Close()
	}

	return closeAndStop, nil
}

func waitForStream(
	ctx context.Context,
	js natsjetstream.JetStream,
	name string,
) (natsjetstream.Stream, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	backoff := 500 * time.Millisecond
	for {
		s, err := js.Stream(ctx, name)
		if err == nil {
			return s, nil
		}
		if !errors.Is(err, natsjetstream.ErrStreamNotFound) {
			return nil, fmt.Errorf("jetstream stream %q lookup: %w", name, err)
		}

		slog.Info("stream not found, retrying", "name", name, "retry_in", backoff)

		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("waiting for stream %q: %w", name, ctx.Err())
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, 10*time.Second)
	}
}

func PublishMockData(cfg *config.Config, ctx context.Context) error {
	natsURL := cfg.NatsAddr
	tls, err := tlsconfig.ClientConfig(tlsconfig.Files(cfg.TLSConfigFiles))
	if err != nil {
		return fmt.Errorf("tlsconfig#ServerConfig fetch: %w", err)
	}
	nc, err := nats.Connect(natsURL, nats.Secure(tls))
	if err != nil {
		return fmt.Errorf("nats connect %s: %w", natsURL, err)
	}
	defer nc.Close()

	js, err := natsjetstream.New(nc)
	if err != nil {
		return fmt.Errorf("natsjetstream: %w", err)
	}

	// TODO: Add this to sharing service!!
	//
	_, err = js.CreateOrUpdateStream(ctx, natsjetstream.StreamConfig{
		Name:        "SHARING_SERVICE",
		Description: "All streams from sharing-service",
		Subjects:    []string{"sharing.>"},
		Storage:     natsjetstream.FileStorage,
	})
	if err != nil {
		return fmt.Errorf("natsjetstream: %w", err)
	}

	for i := range 5 {
		if i%2 == 0 {
			time.Sleep(5 * time.Second)
		}
		if _, err := js.Publish(ctx,
			"sharing.FileShared",
			fmt.Appendf(nil, "[%d] Hello, World!", i)); err != nil {
			return fmt.Errorf("nats publush: %w", err)
		}
	}

	return nil
}
