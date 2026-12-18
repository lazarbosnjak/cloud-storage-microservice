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

	createuser "user-service/internal/application/user/create"
	"user-service/internal/infrastructure/mongodb"
	"user-service/internal/infrastructure/tracing"
	"user-service/internal/startup/config"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	pb "proto/user"
	usergrpc "user-service/internal/api/grpc"
	getbyids "user-service/internal/application/user/getbyids"
	storageapp "user-service/internal/application/user/storage"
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
		slog.Error("load tracing tls credentials", "error", err)
		return err
	}

	tp, err := tracing.NewTracerProvider(ctx, s.config.TracingOTLPEndpoint, s.config.TracingServiceName, tracingCreds)
	if err != nil {
		slog.Error("init tracing", "error", err)
		return err
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		if err := tp.Shutdown(shutdownCtx); err != nil {
			slog.Error("tracing provider shutdown", "error", err)
		}
	}()

	grpcAPIServer := s.newAPIServer(ctx)

	creds, err := tlsconfig.ServerCredentials(tlsconfig.Files(s.config.TLSConfigFiles))
	if err != nil {
		return err
	}

	grpcServer := grpc.NewServer(
		grpc.Creds(creds),
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
	)

	pb.RegisterUserServer(grpcServer, grpcAPIServer)
	reflection.Register(grpcServer)

	grpcAddr := ":" + s.config.GrpcPort
	lis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", grpcAddr, err)
	}

	g, gctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		s.logger.Info("gRPC server started", "port", s.config.GrpcPort)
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

	shutdownCtx, cancel := context.WithTimeout(context.Background(), s.config.GracefulShutdownTimeout)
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
		slog.Error("tracing provider shutdown", "error", err)
	}
}

func (s *Server) newAPIServer(ctx context.Context) pb.UserServer {
	// Mongo client
	mongoClient, err := mongodb.NewClient(ctx, s.config)
	if err != nil {
		s.logger.Error("error creating newAPIServer", "err", err.Error())
		os.Exit(1)
	}

	// Collections
	userRepo := mongodb.NewUserRepository(
		mongoClient.Database(s.config.Mongo.Database),
		s.logger)

	// Handlers
	createUserHandler := createuser.NewHandler(userRepo, s.config.DefaultStorageQuota)
	storageHandler := storageapp.NewHandler(userRepo)
	getUsersByIdsHandler := getbyids.NewHandler(userRepo)

	return usergrpc.NewServer(createUserHandler, storageHandler, getUsersByIdsHandler)
}
