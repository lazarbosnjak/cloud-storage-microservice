package startup

import (
	"common/tlsconfig"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"api-gateway/internal/infrastructure/tracing"
	"api-gateway/internal/startup/config"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	pb "proto/api-gateway"
)

type Server struct {
	config *config.Config
	logger *slog.Logger
}

func NewServer(config *config.Config, logger *slog.Logger) *Server {
	return &Server{config: config, logger: logger}
}

func (s *Server) Start() {
	if err := s.run(); err != nil {
		s.logger.Error("server exited with error", "err", err)
		os.Exit(1)
	}
	s.logger.Info("service stopped")
}

func (s *Server) run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Jaeger's OTLP receiver requires mTLS, so export spans with this service's own certificate.
	tracingCreds, err := tlsconfig.ClientCredentials(tlsconfig.Files(s.config.TLSConfigFiles))
	if err != nil {
		return fmt.Errorf("load tracing tls credentials: %w", err)
	}

	// Tracing: must be set up before anything is instrumented.
	tp, err := tracing.NewTracerProvider(ctx, s.config.TracingServiceName, s.config.TracingOTLPEndpoint, tracingCreds)
	if err != nil {
		return fmt.Errorf("init tracer: %w", err)
	}

	// Downstream services
	conns, closeConns, err := s.dialServices()
	if err != nil {
		return err
	}
	defer closeConns()

	// gRPC server
	creds, err := tlsconfig.ServerCredentials(tlsconfig.Files(s.config.TLSConfigFiles))
	if err != nil {
		return err
	}
	grpcServer := grpc.NewServer(
		grpc.Creds(creds),
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
	)
	pb.RegisterApiGatewayServer(grpcServer, s.newAPIServer(conns))
	reflection.Register(grpcServer)

	grpcAddr := ":" + s.config.GrpcServerPort
	lis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", grpcAddr, err)
	}

	// REST gateway
	rest, err := s.newRESTServer(ctx)
	if err != nil {
		return err
	}
	defer s.closeConn("rest gateway", rest.conn)

	siloProxy, err := s.newSiloProxyServer()
	if err != nil {
		return fmt.Errorf("create silo proxy server: %w", err)
	}

	g, gctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		s.logger.Info("gRPC server started", "port", s.config.GrpcServerPort)
		if err := grpcServer.Serve(lis); err != nil {
			return fmt.Errorf("grpc serve: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		s.logger.Info("REST server started", "port", s.config.RestServerPort)
		if err := rest.server.ListenAndServeTLS(
			"", "", // takes config from rest.go
		); err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("rest server error: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		s.logger.Info("Silo proxy server started", "port", s.config.SiloProxyPort)
		if err := siloProxy.ListenAndServeTLS("", ""); err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("silo proxy server error: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		rest.rateLimiter.RunCleanup(gctx)
		return nil
	})

	g.Go(func() error {
		<-gctx.Done()
		s.shutdown(rest.server, siloProxy, grpcServer, tp)
		return nil
	})

	return g.Wait()
}

func (s *Server) shutdown(gwServer *http.Server, siloProxy *http.Server, grpcServer *grpc.Server, tp *sdktrace.TracerProvider) {
	s.logger.Info("gracefully shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), s.config.GracefulShutdownTimeout)
	defer cancel()

	if err := gwServer.Shutdown(ctx); err != nil {
		s.logger.Error("failed to shut down REST server", "err", err)
	}

	if err := siloProxy.Shutdown(ctx); err != nil {
		s.logger.Error("failed to shut down silo proxy server", "err", err)
	}

	done := make(chan struct{})
	go func() {
		grpcServer.GracefulStop()
		done <- struct{}{}
	}()

	select {
	case <-done:
	case <-ctx.Done():
		s.logger.Warn("graceful shutdown timeout exceeded; forcing stop...")
		grpcServer.Stop()
	}

	// Flush the remaining buffered spans to Jaeger. Done last, after the servers
	// stopped, so the spans of in-flight requests are not lost.
	if err := tp.Shutdown(ctx); err != nil {
		s.logger.Error("failed to shut down tracer provider", "err", err)
	}
}
