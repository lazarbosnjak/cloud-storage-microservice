package startup

import (
	"common/tlsconfig"
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	notificationgrpc "notification-service/internal/api/grpc"
	"notification-service/internal/api/jetstream"
	getbyuser "notification-service/internal/application/notification/get_by_user"
	"notification-service/internal/infrastructure/db/cassandra"
	"notification-service/internal/infrastructure/tracing"
	"notification-service/internal/startup/config"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	pb "proto/notification"
)

type Server struct {
	cfg    *config.Config
	logger *slog.Logger
}

func NewServer(cfg *config.Config, logger *slog.Logger) *Server {
	return &Server{
		cfg:    cfg,
		logger: logger,
	}
}

func (s *Server) Start() {
	if err := s.run(); err != nil {
		s.logger.Error("error initiating the server", "err", err)
		os.Exit(1)
	}
	s.logger.Info("service stopped running")
}

func (s *Server) run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Jaeger's OTLP receiver requires mTLS, so export spans with this service's own certificate.
	tracingCreds, err := tlsconfig.ClientCredentials(tlsconfig.Files(s.cfg.TLSConfigFiles))
	if err != nil {
		return fmt.Errorf("load tracing tls credentials: %w", err)
	}

	tp, err := tracing.NewTracerProvider(ctx, s.cfg.Tracing.OTLPEndpoint, s.cfg.Tracing.Servicename, tracingCreds)
	if err != nil {
		return fmt.Errorf("initiating tracer provider: %w", err)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := tp.Shutdown(shutdownCtx); err != nil {
			slog.Error("trace provider shutdown", "err", err)
		}
	}()

	creds, err := tlsconfig.ServerCredentials(tlsconfig.Files(s.cfg.TLSConfigFiles))
	if err != nil {
		return err
	}
	grpcServer := grpc.NewServer(
		grpc.Creds(creds),
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
	)

	notifGRPCServer, err := s.newGRPCServer()
	if err != nil {
		return err
	}

	pb.RegisterNotificationServer(grpcServer, notifGRPCServer)
	reflection.Register(grpcServer)

	grpcAddr := ":" + s.cfg.GrpcPort
	lis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", grpcAddr, err)
	}

	// TEST: NATS
	///////////////////////////////////

	go func() {
		if err := jetstream.PublishMockData(s.cfg, ctx); err != nil {
			slog.Info("ermm errro", "error", err)
		}
	}()

	closeAndStopJS, err := jetstream.InitializeJetStream(ctx, s.cfg)
	if err != nil {
		return fmt.Errorf("initialize jetstream: %w", err)
	}
	defer closeAndStopJS()

	///////////////////////////////////
	///////////////////////////////////

	g, gctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		s.logger.Info("gRPC server started", "port", s.cfg.GrpcPort)
		if err := grpcServer.Serve(lis); err != nil {
			return fmt.Errorf("grpc serve: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		<-gctx.Done()
		s.shutdown(grpcServer, tp)
		return nil
	})

	return g.Wait()
}

func (s *Server) shutdown(grpcServer *grpc.Server, tp *sdktrace.TracerProvider) {
	s.logger.Info("gracefully shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), s.cfg.GracefulShutdownTimeout)
	defer cancel()

	done := make(chan struct{})
	go func() {
		grpcServer.GracefulStop()
		done <- struct{}{}
	}()

	select {
	case <-done:
	case <-shutdownCtx.Done():
		s.logger.Warn("graceful shutdown timeout exceeded; forcing stop...")
		grpcServer.Stop()
	}

	if err := tp.Shutdown(shutdownCtx); err != nil {
		slog.Error("trace provider shutdown", "error", err)
	}
}

func (s *Server) newGRPCServer() (pb.NotificationServer, error) {
	notifRepo, err := cassandra.NewNotificationsRepository(s.cfg)
	if err != nil {
		return nil, err
	}

	notifGetByUserHandler := getbyuser.NewHandler(notifRepo)

	return notificationgrpc.NewServer(
		notifGetByUserHandler,
	), nil
}
