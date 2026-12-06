package startup

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"auth-service/internal/handler"
	"auth-service/internal/infrastructure/db"
	"auth-service/internal/infrastructure/mailhog"
	"auth-service/internal/infrastructure/repository"
	"auth-service/internal/infrastructure/tracing"
	"auth-service/internal/service"
	"auth-service/internal/startup/config"
	"auth-service/internal/token"

	"common/grpccommon"
	pb "proto/auth"

	"github.com/sony/gobreaker"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
)

type Service struct {
	cfg *config.Config
}

func Start() {
	if err := run(); err != nil {
		slog.Error("service exited with error", "error", err)
		os.Exit(1)
	}
	slog.Info("service stopped")
}

// FIXME:
// Make this a method of *Service so you
// get access to configurations through it
func run() error {
	// Setting up KILL signal
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Loading configurations
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config", "error", err)
		return err
	}

	tp, err := tracing.NewTracerProvider(ctx, cfg.Tracing.ServiceName, cfg.Tracing.OTLPEndpoint)
	if err != nil {
		slog.Error("init tracing", "error", err)
		return err
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := tp.Shutdown(shutdownCtx); err != nil {
			slog.Error("shutdown tracer provider", "error", err)
		}
	}()

	// Initializing connection pool
	pool, err := db.CreateNewPooling(ctx, cfg.Postgres)
	if err != nil {
		slog.Error("create pooling", "error", err)
		return err
	}
	defer pool.Close()

	// If database is new, we will automatically create table
	if err := db.RunMigrations(cfg.Postgres.GetDataSourceName()); err != nil {
		slog.Error("running migrations", "error", err)
		return err
	}

	// Getting token issuer that uses jwt
	issuer, err := token.NewIssuer(cfg.Token)
	if err != nil {
		return err
	}

	breakerSettings := gobreaker.Settings{
		Name: "user-service",
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures >= uint32(cfg.Service.BreakerFailureTreshold)
		},
		Timeout:  cfg.Service.BreakerCooldown,
		Interval: cfg.Service.BreakerIntervalCounter,
	}

	userConn, err := grpc.NewClient(
		cfg.Service.UserServiceGRPCAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
		grpc.WithChainUnaryInterceptor(grpccommon.NewBreakerInterceptor(breakerSettings), grpccommon.DefaultTimeoutInterceptor(cfg.Service.DefaultGlobalRequestTimeout)),
	)
	if err != nil {
		return fmt.Errorf("create user gRPC connection: %w", err)
	}
	defer func() {
		if err := userConn.Close(); err != nil {
			slog.Error("close connection error")
		}
	}()

	// Connecting everything
	refreshRepo := repository.NewRefreshTokenRepository(pool)
	repo := repository.NewCredentialRepository(pool)
	verificationTokenRepo := repository.NewVerificationTokenRepository(pool)
	userGRPCClient := handler.NewGRPCUserClient(userConn)
	mailhogServer := mailhog.NewServer(cfg)
	otpRepo := repository.NewOtpCodeRepository(pool)
	svc, err := service.NewAuthService(repo, refreshRepo, otpRepo, verificationTokenRepo, cfg, issuer, userGRPCClient, mailhogServer)
	if err != nil {
		return err
	}
	authHandler := handler.NewAuthHandler(*svc)

	// Adding a default admin account. Used mainly in testing purposes
	if cfg.Service.AdminEmail != "" {
		if err := svc.EnsureAdmin(ctx, cfg.Service.AdminEmail, cfg.Service.AdminPassword); err != nil {
			slog.Error("bootstrap admin", "error", err)
			return fmt.Errorf("error while bootstraping admin: %w", err)
		}
	}

	// Basic listener for our grpc port
	lis, err := net.Listen("tcp", ":"+cfg.Service.GRPCPort)
	if err != nil {
		slog.Error("grcp listen", "error", err)
		return err
	}

	// Setting up grpc server and allowing direct access to external network via grpc
	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(handler.LoggingInterceptor),
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
	)
	pb.RegisterAuthServer(grpcServer, authHandler)
	reflection.Register(grpcServer)

	runCleanup := func(ctx context.Context) {
		ticker := time.NewTicker(cfg.Token.CleanupInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				runCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
				n, err := svc.CleanupExpiredRefreshTokens(runCtx)
				cancel()
				if err != nil {
					slog.Error("refresh token cleanup failed", "error", err)
					continue
				}
				if n > 0 {
					slog.Info("refresh token cleanup", "deleted_rows", n)
				}
			}
		}
	}

	g, gctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		slog.Info("service started", "port", cfg.Service.GRPCPort)
		if err := grpcServer.Serve(lis); err != nil {
			return fmt.Errorf("grpc serve: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		runCleanup(gctx)
		return nil
	})

	g.Go(func() error {
		<-gctx.Done()
		shutdown(grpcServer, tp, time.Duration(cfg.Service.GracefulShutdownTimeout)*time.Second)
		return nil
	})

	return g.Wait()
}

func shutdown(grpcServer *grpc.Server, tp *sdktrace.TracerProvider, timeout time.Duration) {
	slog.Info("gracefully shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	done := make(chan struct{})
	go func() {
		grpcServer.GracefulStop()
		close(done)
	}()

	select {
	case <-done:
	case <-ctx.Done():
		slog.Warn("graceful shutdown timeout exceeded; forcing stop")
		grpcServer.Stop()
	}

	if err := tp.Shutdown(ctx); err != nil {
		slog.Error("shutdown tracer provider", "error", err)
	}
}
