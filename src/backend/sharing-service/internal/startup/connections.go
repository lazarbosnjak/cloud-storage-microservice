package startup

import (
	"common/grpccommon"
	"common/tlsconfig"
	"fmt"

	"sharing-service/internal/startup/config"

	"github.com/sony/gobreaker"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
)

type serviceConns struct {
	user *grpc.ClientConn
}

func (s *Server) dialServices() (*serviceConns, func(), error) {
	type namedConn struct {
		name string
		conn *grpc.ClientConn
	}
	var opened []namedConn

	closeAll := func() {
		for _, c := range opened {
			s.closeConn(c.name, c.conn)
		}
	}

	dial := func(name, addr string) (*grpc.ClientConn, error) {
		conn, err := dialGRPC(*s.cfg, name, addr)
		if err != nil {
			closeAll()
			return nil, fmt.Errorf("create %s gRPC connection: %w", name, err)
		}
		opened = append(opened, namedConn{name: name, conn: conn})
		return conn, nil
	}

	var (
		conns serviceConns
		err   error
	)
	if conns.user, err = dial("user-service", s.cfg.UserServiceGRPCAddr); err != nil {
		return nil, nil, err
	}

	return &conns, closeAll, nil
}

func (s *Server) closeConn(name string, conn *grpc.ClientConn) {
	if err := conn.Close(); err != nil {
		s.logger.Error("close gRPC connection", "target", name, "err", err)
	}
}

func dialGRPC(config config.Config, name string, addr string) (*grpc.ClientConn, error) {
	creds, err := tlsconfig.ClientCredentials(tlsconfig.Files(config.TLSConfigFiles))
	if err != nil {
		return nil, err
	}

	breakerSettings := gobreaker.Settings{
		Name: name,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures >= uint32(config.CircutBreaker.BreakerFailureThreshold)
		},
		Timeout:  config.CircutBreaker.BreakerCooldown,
		Interval: config.CircutBreaker.BreakerIntervalCounter,
	}

	return grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(creds),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
		grpc.WithChainUnaryInterceptor(
			grpccommon.NewBreakerInterceptor(breakerSettings),
			grpccommon.DefaultTimeoutInterceptor(config.CircutBreaker.DefaultGlobalRequestTimeout),
		),
	)
}
