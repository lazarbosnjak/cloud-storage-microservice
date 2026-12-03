package create

import (
	"context"

	"user-service/internal/domain"

	"go.opentelemetry.io/otel"
	otelcodes "go.opentelemetry.io/otel/codes"
)

var tracer = otel.Tracer("user-service/internal/application/user/create")

type RegisterUser interface {
	Create(context.Context, domain.User) error
}

type Query struct {
	ID        string
	Email     string
	FirstName string
	LastName  string
}

type Handler struct {
	repository          RegisterUser
	defaultStorageQuota int64
}

func NewHandler(repository RegisterUser, defaultStorageQuota int64) *Handler {
	return &Handler{
		repository:          repository,
		defaultStorageQuota: defaultStorageQuota,
	}
}

func (h *Handler) Register(ctx context.Context, query Query) (err error) {
	ctx, span := tracer.Start(ctx, "Handler.Register")
	defer func() {
		if err != nil {
			span.RecordError(err)
			span.SetStatus(otelcodes.Error, err.Error())
		}
		span.End()
	}()

	user := domain.User{
		ID:           query.ID,
		Email:        query.Email,
		FirstName:    query.FirstName,
		LastName:     query.LastName,
		StorageQuota: h.defaultStorageQuota,
		StorageUsed:  0,
	}

	return h.repository.Create(ctx, user)
}
