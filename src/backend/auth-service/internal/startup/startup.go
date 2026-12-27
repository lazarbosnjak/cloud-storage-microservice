package startup

import (
	"common/grpccommon"
	"common/tlsconfig"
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

	pb "proto/auth"

	"github.com/sony/gobreaker"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
)

type Service struct {
	config *config.Config
}

func Start() {
	s := &Service{}
	if err := s.run(); err != nil {
		slog.Error("service exited with error", "error", err)
		os.Exit(1)
	}
	slog.Info("service stopped")
}

func (s *Service) run() error {
	// Setting up KILL signal
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Loading configurations
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config", "error", err)
		return err
	}
	s.config = cfg

	// Jaeger's OTLP receiver requires mTLS, so export spans with this service's own certificate.
	tracingCreds, err := tlsconfig.ClientCredentials(tlsconfig.Files(s.config.TLSConfigFiles))
	if err != nil {
		slog.Error("load tracing tls credentials", "error", err)
		return err
	}

	tp, err := tracing.NewTracerProvider(ctx, s.config.Tracing.ServiceName, s.config.Tracing.OTLPEndpoint, tracingCreds)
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
	pool, err := db.CreateNewPooling(ctx, s.config.Postgres)
	if err != nil {
		slog.Error("create pooling", "error", err)
		return err
	}
	defer pool.Close()

	// If database is new, we will automatically create table
	if err := db.RunMigrations(s.config.Postgres.GetDataSourceName()); err != nil {
		slog.Error("running migrations", "error", err)
		return err
	}

	// Getting token issuer that uses jwt
	issuer, err := token.NewIssuer(s.config.Token)
	if err != nil {
		return err
	}

	clientCreds, err := tlsconfig.ClientCredentials(tlsconfig.Files(cfg.TLSConfigFiles))
	if err != nil {
		return err
	}

	retryPolicies := map[string]grpccommon.RetryPolicy{
		"/user.User/Ping": {
			MaxAttempts:    3,
			BaseBackoff:    100 * time.Millisecond,
			MaxBackoff:     time.Second,
			RetryableCodes: []codes.Code{codes.Unavailable, codes.DeadlineExceeded},
		},
		"/user.User/GetStorage": {
			MaxAttempts:    3,
			BaseBackoff:    100 * time.Millisecond,
			MaxBackoff:     time.Second,
			RetryableCodes: []codes.Code{codes.Unavailable, codes.DeadlineExceeded},
		},
		"/user.User/CreateUser": {
			MaxAttempts:    2,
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
			return counts.ConsecutiveFailures >= uint32(s.config.Service.BreakerFailureThreshold)
		},
		Timeout:  s.config.Service.BreakerCooldown,
		Interval: s.config.Service.BreakerIntervalCounter,
	}

	userConn, err := grpc.NewClient(
		s.config.Service.UserServiceGRPCAddr,
		grpc.WithTransportCredentials(clientCreds),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
		grpc.WithChainUnaryInterceptor(
			grpccommon.NewBreakerInterceptor(breakerSettings),
			grpccommon.NewRetryInterceptor(policyFor, slog.Default()),
			grpccommon.DefaultTimeoutInterceptor(s.config.Service.DefaultGlobalRequestTimeout),
		),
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
	mailhogServer := mailhog.NewServer(*s.config)
	otpRepo := repository.NewOtpCodeRepository(pool)
	svc, err := service.NewAuthService(repo, refreshRepo, otpRepo, verificationTokenRepo, *s.config, issuer, userGRPCClient, mailhogServer)
	if err != nil {
		return err
	}
	authHandler := handler.NewAuthHandler(*svc)

	// Adding a default admin account. Used mainly in testing purposes
	if s.config.Service.AdminEmail != "" {
		if err := svc.EnsureAdmin(ctx, s.config.Service.AdminEmail, s.config.Service.AdminPassword); err != nil {
			slog.Error("bootstrap admin", "error", err)
			return fmt.Errorf("error while bootstraping admin: %w", err)
		}
	}

	// Basic listener for our grpc port
	lis, err := net.Listen("tcp", ":"+s.config.Service.GRPCPort)
	if err != nil {
		slog.Error("grcp listen", "error", err)
		return err
	}

	// Setting up grpc server and allowing direct access to external network via grpc
	creds, err := tlsconfig.ServerCredentials(tlsconfig.Files(cfg.TLSConfigFiles))
	if err != nil {
		return err
	}
	grpcServer := grpc.NewServer(
		grpc.Creds(creds),
		grpc.UnaryInterceptor(handler.LoggingInterceptor),
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
	)
	pb.RegisterAuthServer(grpcServer, authHandler)
	reflection.Register(grpcServer)

	runCleanup := func(ctx context.Context) {
		ticker := time.NewTicker(s.config.Token.CleanupInterval)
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
		slog.Info("service started", "port", s.config.Service.GRPCPort)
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
		shutdown(grpcServer, tp, time.Duration(s.config.Service.GracefulShutdownTimeout)*time.Second)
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
