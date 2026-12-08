package grpccommon

import (
	"context"
	"log/slog"
	"math/rand"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type RetryPolicy struct {
	MaxAttempts    int
	BaseBackoff    time.Duration
	MaxBackoff     time.Duration
	RetryableCodes []codes.Code
}

func NewRetryInterceptor(policyFor func(method string) (RetryPolicy, bool), logger *slog.Logger) grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req, reply any,
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		policy, ok := policyFor(method)
		if !ok {
			return invoker(ctx, method, req, reply, cc, opts...)
		}

		var lastErr error
		for attempt := 1; attempt <= policy.MaxAttempts; attempt++ {
			if attempt > 1 {
				logger.Warn("retrying rpc",
					"method", method,
					"attempt", attempt,
					"max_attempts", policy.MaxAttempts,
					"err", lastErr,
				)
				if err := sleepWithContext(ctx, backoffFor(policy, attempt)); err != nil {
					return lastErr
				}
			}

			err := invoker(ctx, method, req, reply, cc, opts...)
			if err == nil {
				return nil
			}
			lastErr = err

			if !isRetryable(policy, err) || ctx.Err() != nil {
				return err
			}
		}
		return lastErr
	}
}

func isRetryable(p RetryPolicy, err error) bool {
	st, ok := status.FromError(err)
	if !ok {
		return false
	}
	for _, c := range p.RetryableCodes {
		if st.Code() == c {
			return true
		}
	}
	return false
}

func backoffFor(p RetryPolicy, attempt int) time.Duration {
	d := p.BaseBackoff << (attempt - 2)
	if d > p.MaxBackoff || d <= 0 {
		d = p.MaxBackoff
	}

	return d/2 + time.Duration(rand.Int63n(int64(d)))
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	select {
	case <-time.After(d):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
