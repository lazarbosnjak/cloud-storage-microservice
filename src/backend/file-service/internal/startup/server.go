package startup

import (
	"common/grpccommon"
	"context"
	"fmt"
	"log/slog"
	"net"
	"os/signal"
	"syscall"
	"time"

	"file-service/internal/application/file"
	"file-service/internal/application/folder"
	"file-service/internal/application/ping"
	userclient "file-service/internal/infrastructure/clients/user"
	"file-service/internal/infrastructure/database"
	infrarepo "file-service/internal/infrastructure/repository"
	"file-service/internal/infrastructure/tracing"
	"file-service/internal/startup/config"
	transportgrpc "file-service/internal/transport/grpc"

	pb "proto/file"

	"github.com/sony/gobreaker"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
)

type Server struct {
	config *config.Config
	logger *slog.Logger
}

func NewServer(cfg *config.Config, logger *slog.Logger) *Server {
	return &Server{
		config: cfg,
		logger: logger,
	}
}

func (s *Server) Start() error {
	return s.run()
}

func (s *Server) run() error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	tp, err := tracing.NewTracerProvider(ctx, s.config.TracingOTLPEndpoint, s.config.TracingServiceName)
	if err != nil {
		return fmt.Errorf("initiate tracer provider: %w", err)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := tp.Shutdown(shutdownCtx); err != nil {
			slog.Error("initiate tracer provider", "error", err)
		}
	}()

	mongoClient, err := database.ConnectMongoDB(ctx, s.config)
	if err != nil {
		return fmt.Errorf("connect to MongoDB: %w", err)
	}

	s.logger.Info("successfully connected to MongoDB")

	defer func() {
		disconnectCtx, cancel := context.WithTimeout(
			context.Background(),
			s.config.MongoDisconnectTimeout,
		)
		defer cancel()

		if err := mongoClient.Disconnect(disconnectCtx); err != nil {
			s.logger.Error("failed to disconnect from MongoDB", "err", err)
		} else {
			s.logger.Info("MongoDB connection closed successfully")
		}
	}()

	listener, err := net.Listen("tcp", ":"+s.config.GRPCPort)
	if err != nil {
		return fmt.Errorf("start gRPC listener: %w", err)
	}
	defer listener.Close()

	grpcServer := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
	)

	db := mongoClient.Database(s.config.MongoDB)

	indexCtx, indexCancel := context.WithTimeout(ctx, s.config.MongoPingTimeout)
	err = infrarepo.EnsureFileIndexes(indexCtx, db)
	indexCancel()
	if err != nil {
		return fmt.Errorf("initialize file indexes: %w", err)
	}

	retryPolicies := map[string]grpccommon.RetryPolicy{
		"/user.User/GetStorage": {
			MaxAttempts:    3,
			BaseBackoff:    100 * time.Millisecond,
			MaxBackoff:     time.Second,
			RetryableCodes: []codes.Code{codes.Unavailable},
		},
		"/user.User/AdjustStorageUsage": {
			MaxAttempts:    2,
			BaseBackoff:    100 * time.Millisecond,
			MaxBackoff:     time.Second,
			RetryableCodes: []codes.Code{codes.Unavailable},
		},
	}
	policyFor := func(method string) (grpccommon.RetryPolicy, bool) {
		p, ok := retryPolicies[method]
		return p, ok
	}

	breakerSettings := gobreaker.Settings{
		Name: "user-service",
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures >= uint32(s.config.BreakerFailureThreshold)
		},
		Timeout:  s.config.BreakerCooldown,
		Interval: s.config.BreakerIntervalCounter,
	}

	s.logger.Info("file indexes initialized successfully")
	quotaClient, err := userclient.NewClient(
		s.config.UserServiceAddress,
		s.config.UserServiceTimeout,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
		grpc.WithChainUnaryInterceptor(
			grpccommon.NewBreakerInterceptor(breakerSettings),
			grpccommon.NewRetryInterceptor(policyFor, s.logger),
			grpccommon.DefaultTimeoutInterceptor(s.config.DefaultGlobalRequestTimeout),
		),
	)
	if err != nil {
		return fmt.Errorf("initialize user service client: %w", err)
	}

	defer func() {
		if err := quotaClient.Close(); err != nil {
			s.logger.Error("failed to close user service client", "err", err)
		}
	}()

	s.logger.Info("user service gRPC client initialized")

	folderRepository := infrarepo.NewFolderRepository(db)
	fileRepository := infrarepo.NewFileRepository(db)

	pingHandler := ping.NewHandler(s.config.PingDelay)
	createFileHandler := file.NewUploadHandler(fileRepository, folderRepository, quotaClient)
	createFolderHandler := folder.NewCreateHandler(folderRepository)

	renameFileHandler := file.NewRenameHandler(fileRepository)
	renameFolderHandler := folder.NewRenameHandler(folderRepository)

	listContentsHandler := folder.NewListContentsHandler(
		folderRepository,
		fileRepository,
	)

	getFileHandler := file.NewGetHandler(fileRepository)
	getFolderHandler := folder.NewGetHandler(folderRepository)

	pb.RegisterFileServer(
		grpcServer,
		transportgrpc.NewServer(
			pingHandler,
			createFileHandler,
			createFolderHandler,
			renameFileHandler,
			renameFolderHandler,
			listContentsHandler,
			getFileHandler,
			getFolderHandler,
		),
	)

	reflection.Register(grpcServer)

	g, gctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		s.logger.Info("gRPC server started", "port", s.config.GRPCPort)

		if err := grpcServer.Serve(listener); err != nil {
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

func (s *Server) shutdown(
	grpcServer *grpc.Server,
	tp *sdktrace.TracerProvider,
) {
	s.logger.Info("gracefully shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), s.config.GracefulShutdownTimeout)
	defer cancel()

	done := make(chan struct{})
	go func() {
		grpcServer.GracefulStop()
		close(done)
	}()

	select {
	case <-done:
		s.logger.Info("gRPC server stopped gracefully")

	case <-shutdownCtx.Done():
		s.logger.Warn("graceful shutdown timeout exceeded; forcing stop")
		grpcServer.Stop()
		<-done
	}

	if err := tp.Shutdown(shutdownCtx); err != nil {
		s.logger.Error("shutdown tracer provider", "error", err)
	}
}
