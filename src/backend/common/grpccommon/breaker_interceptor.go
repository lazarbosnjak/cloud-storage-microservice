package grpccommon

import (
	"context"
	"errors"

	"github.com/sony/gobreaker"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func NewBreakerInterceptor(settings gobreaker.Settings) grpc.UnaryClientInterceptor {
	cb := gobreaker.NewCircuitBreaker(settings)

	return func(
		ctx context.Context,
		method string,
		req, reply any,
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		_, err := cb.Execute(func() (any, error) {
			return nil, invoker(ctx, method, req, reply, cc, opts...)
		})
		if errors.Is(err, gobreaker.ErrOpenState) {
			return status.Error(codes.Unavailable, "upstream service unavailable")
		}
		return err
	}
}
