package jetstream

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"notification-service/internal/application/notification/create"
	"notification-service/internal/domain/model"

	"github.com/gocql/gocql"
	natsjetstream "github.com/nats-io/nats.go/jetstream"
)

type SharingServiceStream struct {
	stream natsjetstream.Stream

	// Has FilterSubject set as "sharing.>"
	sharingConsumer natsjetstream.Consumer

	CreateNotificationHandler *create.Handler
}

func NewSharingServiceStream(
	ctx context.Context,
	js natsjetstream.JetStream,
	createNotificationHandler *create.Handler,
) (*SharingServiceStream, error) {
	stream, err := waitForStream(ctx, js, "SHARING_SERVICE")
	if err != nil {
		return nil, fmt.Errorf("jetstream get stream: %w", err)
	}

	c, err := stream.CreateOrUpdateConsumer(ctx, natsjetstream.ConsumerConfig{
		Durable:       "NOTIFICATION_SERVICE",
		FilterSubject: "sharing.>",
		AckPolicy:     natsjetstream.AckExplicitPolicy,
		DeliverPolicy: natsjetstream.DeliverAllPolicy,
	})
	if err != nil {
		return nil, fmt.Errorf("jetstream create consumer: %w", err)
	}

	return &SharingServiceStream{
		stream:                    stream,
		sharingConsumer:           c,
		CreateNotificationHandler: createNotificationHandler,
	}, nil
}

func (s *SharingServiceStream) ConsumeAll(
	ctx context.Context,
) (stop func(), err error) {
	// FIXME:
	// Following needs to be updated once sharing service actually
	// exposes it's subjects
	cc, _ := s.sharingConsumer.Consume(func(msg natsjetstream.Msg) {
		var p model.Payload
		slog.Info("recieved subject", "subject", msg.Subject())
		switch msg.Subject() {
		case "sharing.FileShared":
			p = &model.FileShared{}
		case "sharing.FolderShared":
			p = &model.FolderShared{}
		case "sharing.FileAddedToSharedFolder":
			p = &model.FileAddedToSharedFolder{}
		case "sharing.SharedFileNewVersion":
			p = &model.SharedFileNewVersion{}
		default:
			slog.Info("unknown subject", "subject", msg.Subject())
			if err := msg.Term(); err != nil {
				slog.Error("jetstream message termnation", "err", err)
			}
			return
		}
		if err := json.Unmarshal(msg.Data(), p); err != nil {
			slog.Error("malformed payload", "payload", msg.Data(), "err", err)
			if err := msg.Term(); err != nil {
				slog.Error("jetstream message termnation", "err", err)
			}
			return
		}

		cmd := create.Command{
			UserID:  gocql.UUID{}, // WILL GET FROM msg.Data()
			Payload: p,
		}
		if _, err := s.CreateNotificationHandler.Handle(ctx, cmd); err != nil {
			if err := msg.NakWithDelay(10 * time.Second); err != nil {
				slog.Error("jetstream message nack", "err", err)
			}
			return
		}
		if err := msg.Ack(); err != nil {
			slog.Error("jetstream message ack", "err", err)
		}
	})
	stop = func() {
		cc.Stop()
	}

	return stop, nil
}
