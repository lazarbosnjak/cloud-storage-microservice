package startup

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"

	"api-gateway/internal/api/gateway"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "proto/api-gateway"
)

type restServer struct {
	server      *http.Server
	rateLimiter *gateway.IPRateLimitHandler
	conn        *grpc.ClientConn
}

func (s *Server) newRESTServer(ctx context.Context) (*restServer, error) {
	conn, err := dialGRPC(*s.config, "rest-server", "localhost:"+s.config.GrpcServerPort)
	if err != nil {
		return nil, fmt.Errorf("create gateway client: %w", err)
	}

	jwtHandler, err := gateway.NewJwtHandler(s.config)
	if err != nil {
		s.closeConn("rest gateway", conn)
		return nil, fmt.Errorf("create jwt handler: %w", err)
	}

	gwMux := runtime.NewServeMux(
		gateway.CookieSetter(),
		gateway.CookieGetter(),
		runtime.WithErrorHandler(gateway.ProblemErrorHandler),
		gateway.WithIdentityMetadata(),
		gateway.BlockMetadataSpoofing(),
		gateway.WithRouteSpanName(),
	)
	if err := pb.RegisterApiGatewayHandler(ctx, gwMux, conn); err != nil {
		s.closeConn("rest gateway", conn)
		return nil, fmt.Errorf("register gateway handler: %w", err)
	}

	reject := func(w http.ResponseWriter, r *http.Request) {
		gateway.ProblemErrorHandler(r.Context(), gwMux, &runtime.JSONPb{}, w, r,
			status.Error(codes.Unauthenticated, "invalid token"))
	}

	rateLimiter := gateway.NewRateLimitHandler(s.config)

	tooMany := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gateway.ProblemErrorHandler(r.Context(), gwMux, &runtime.JSONPb{}, w, r,
			status.Error(codes.ResourceExhausted, "rate limit exceeded"))
	})

	rootHandler := gateway.TracingHandler(
		rateLimiter.Middleware(jwtHandler.Middleware(gwMux, reject), tooMany),
		s.config.TracingServiceName,
	)

	cert, err := tls.LoadX509KeyPair(
		s.config.TLSConfigFiles.CertFile,
		s.config.TLSConfigFiles.KeyFile,
	)
	if err != nil {
		return nil, fmt.Errorf("tlsconfig: load key pair: %w", err)
	}

	return &restServer{
		server: &http.Server{
			Addr:    ":" + s.config.RestServerPort,
			Handler: rootHandler,
			TLSConfig: &tls.Config{
				Certificates: []tls.Certificate{cert},
				MinVersion:   tls.VersionTLS12,
			},
		},
		rateLimiter: rateLimiter,
		conn:        conn,
	}, nil
}
