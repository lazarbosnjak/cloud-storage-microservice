package grpccommon

import (
	"context"
	"time"

	"google.golang.org/grpc"
)

func DefaultTimeoutInterceptor(defaultTimeout time.Duration) grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req, reply any,
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		if _, ok := ctx.Deadline(); ok {
			return invoker(ctx, method, req, reply, cc, opts...)
		}
		ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
		defer cancel()

		return invoker(ctx, method, req, reply, cc, opts...)
	}
}
