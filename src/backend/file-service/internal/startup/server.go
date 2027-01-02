package startup

import (
	"common/tlsconfig"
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
	"file-service/internal/application/sweeper"
	userclient "file-service/internal/infrastructure/clients/user"
	"file-service/internal/infrastructure/database"
	infrarepo "file-service/internal/infrastructure/repository"
	"file-service/internal/infrastructure/storage"
	"file-service/internal/infrastructure/tracing"
	"file-service/internal/startup/config"
	transportgrpc "file-service/internal/transport/grpc"

	pb "proto/file"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type Server struct {
	config *config.Config
}

func NewServer(cfg *config.Config) *Server {
	return &Server{
		config: cfg,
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

	// Jaeger's OTLP receiver requires mTLS, so export spans with this service's own certificate.
	tracingCreds, err := tlsconfig.ClientCredentials(tlsconfig.Files(s.config.TLSConfigFiles))
	if err != nil {
		return fmt.Errorf("load tracing tls credentials: %w", err)
	}

	tp, err := tracing.NewTracerProvider(ctx, s.config.TracingOTLPEndpoint, s.config.TracingServiceName, tracingCreds)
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

	slog.Info("successfully connected to MongoDB")

	defer func() {
		disconnectCtx, cancel := context.WithTimeout(
			context.Background(),
			s.config.MongoDisconnectTimeout,
		)
		defer cancel()

		if err := mongoClient.Disconnect(disconnectCtx); err != nil {
			slog.Error("failed to disconnect from MongoDB", "err", err)
		} else {
			slog.Info("MongoDB connection closed successfully")
		}
	}()

	siloClient, err := storage.NewSiloClient(ctx, s.config)
	if err != nil {
		slog.Error("connect to silo", "error", err)
		return fmt.Errorf("connect to Silo: %w", err)
	}

	slog.Info("successfully connected to Silo")

	listener, err := net.Listen("tcp", ":"+s.config.GRPCPort)
	if err != nil {
		return fmt.Errorf("start gRPC listener: %w", err)
	}
	defer listener.Close()

	creds, err := tlsconfig.ServerCredentials(tlsconfig.Files(s.config.TLSConfigFiles))
	if err != nil {
		return err
	}
	grpcServer := grpc.NewServer(
		grpc.Creds(creds),
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
	)

	db := mongoClient.Database(s.config.MongoDB)

	indexCtx, indexCancel := context.WithTimeout(ctx, s.config.MongoPingTimeout)
	err = infrarepo.EnsureFileIndexes(indexCtx, db)
	indexCancel()
	if err != nil {
		return fmt.Errorf("initialize file indexes: %w", err)
	}

	slog.Info("file indexes initialized successfully")
	userClient, err := userclient.NewClient(s.config)
	if err != nil {
		return fmt.Errorf("initialize user service client: %w", err)
	}

	defer func() {
		if err := userClient.Close(); err != nil {
			slog.Error("failed to close user service client", "err", err)
		}
	}()

	slog.Info("user service gRPC client initialized")

	folderRepository := infrarepo.NewFolderRepository(db)
	fileRepository := infrarepo.NewFileRepository(db)

	pingHandler := ping.NewHandler(s.config.PingDelay)
	createFolderHandler := folder.NewCreateHandler(folderRepository)

	renameFileHandler := file.NewRenameHandler(fileRepository)
	renameFolderHandler := folder.NewRenameHandler(folderRepository)

	listContentsHandler := folder.NewListContentsHandler(
		folderRepository,
		fileRepository,
	)

	getFileHandler := file.NewGetHandler(fileRepository)
	getFolderHandler := folder.NewGetHandler(folderRepository)

	grantSigner, err := file.NewGrantSigner(s.config.SiloGrantSecret)
	if err != nil {
		return fmt.Errorf("initialize upload grant signer: %w", err)
	}

	presignUploadHandler := file.NewPresignHandler(
		fileRepository,
		folderRepository,
		userClient,
		siloClient,
		grantSigner,
		s.config.SiloUploadURLTTL,
		s.config.SiloGrantTTL,
	)
	confirmUploadHandler := file.NewConfirmHandler(fileRepository, userClient, siloClient, grantSigner)
	presignDownloadHandler := file.NewDownloadHandler(fileRepository, siloClient, s.config.SiloDownloadURLTTL)
	batchDownloadHandler := file.NewBatchDownloadHandler(fileRepository, folderRepository, siloClient, s.config.SiloDownloadURLTTL)

	objectSweeper := sweeper.NewSweeper(
		fileRepository,
		siloClient,
		s.config.SweeperInterval,
		s.config.SweeperEnabled,
		s.config.SweeperOrphanMinAge,
	)

	pb.RegisterFileServer(
		grpcServer,
		transportgrpc.NewServer(
			pingHandler,
			createFolderHandler,
			renameFileHandler,
			renameFolderHandler,
			listContentsHandler,
			getFileHandler,
			getFolderHandler,
			presignUploadHandler,
			confirmUploadHandler,
			presignDownloadHandler,
			batchDownloadHandler,
		),
	)

	reflection.Register(grpcServer)

	g, gctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		objectSweeper.Run(gctx)
		return nil
	})

	g.Go(func() error {
		slog.Info("gRPC server started", "port", s.config.GRPCPort)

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
	slog.Info("gracefully shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), s.config.GracefulShutdownTimeout)
	defer cancel()

	done := make(chan struct{})
	go func() {
		grpcServer.GracefulStop()
		close(done)
	}()

	select {
	case <-done:
		slog.Info("gRPC server stopped gracefully")

	case <-shutdownCtx.Done():
		slog.Warn("graceful shutdown timeout exceeded; forcing stop")
		grpcServer.Stop()
		<-done
	}

	if err := tp.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown tracer provider", "error", err)
	}
}
