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

	sharinggrpc "sharing-service/internal/api/grpc"
	"sharing-service/internal/domain/model"
	"sharing-service/internal/infrastructure/repository"
	"sharing-service/internal/infrastructure/tracing"
	"sharing-service/internal/startup/config"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	pb "proto/sharing"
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

	tp, err := tracing.NewTracerProvider(ctx, s.cfg.Tracing.OTLPEndpoint, s.cfg.Tracing.Servicename)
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

	pb.RegisterSharingServer(grpcServer, sharinggrpc.NewServer())
	reflection.Register(grpcServer)

	grpcAddr := ":" + s.cfg.GrpcPort
	lis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", grpcAddr, err)
	}

	//////////////////////////////
	//////////////////////////////
	// FIXME: REMOVE
	client, err := repository.NewNeo4JClient(ctx, s.cfg)
	if err != nil {
		return err
	}
	group := &model.Group{
		ID:   "",
		Name: "Group1",
		Owner: model.User{
			ID:   "01a2142e-7492-7e33-88c0-2560dbabc6e9",
			Name: "Lazar",
		},
		Members: []model.User{
			{
				ID:   "01a2142e-7492-73c5-92df-17eddcfa8619",
				Name: "Alice",
			},
			{
				ID:   "01a2142e-7492-799f-ae39-e45efcb167b3",
				Name: "Bob",
			},
			{
				ID:   "01a2142e-7492-77cd-9d8e-7e5e65237227",
				Name: "Casey",
			},
		},
	}
	if err := client.CreateGroup(ctx, group); err != nil {
		return err
	}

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
