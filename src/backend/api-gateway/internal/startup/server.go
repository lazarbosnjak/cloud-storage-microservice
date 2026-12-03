package startup

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"api-gateway/internal/api/gateway"
	"api-gateway/internal/application/auth/login"
	"api-gateway/internal/application/auth/logout"
	"api-gateway/internal/application/auth/refresh"
	"api-gateway/internal/application/user/ping"
	"api-gateway/internal/application/user/storage"
	"api-gateway/internal/infrastructure/clients/auth"
	"api-gateway/internal/infrastructure/clients/notification"
	"api-gateway/internal/infrastructure/clients/user"
	"api-gateway/internal/infrastructure/tracing"
	"api-gateway/internal/startup/config"

	gatewaygrpc "api-gateway/internal/api/grpc"
	changePassword "api-gateway/internal/application/auth/change_password"
	forgotPassword "api-gateway/internal/application/auth/forgot_password"
	magiclinksignin "api-gateway/internal/application/auth/magic_link_sign_in"
	register "api-gateway/internal/application/auth/register"
	requestmagiclink "api-gateway/internal/application/auth/request_magic_link"
	resetPassword "api-gateway/internal/application/auth/reset_password"
	verifyotp "api-gateway/internal/application/auth/verify-otp"
	verifyregistration "api-gateway/internal/application/auth/verify_registration"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"

	pb "proto/api-gateway"
	authPb "proto/auth"
	notifPb "proto/notification"
	userPb "proto/user"

	filehandler "api-gateway/internal/application/file/file"
	folderhandler "api-gateway/internal/application/file/folder"
	fileclient "api-gateway/internal/infrastructure/clients/file"
	filePb "proto/file"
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

	// Tracing: must be set up before anything is instrumented.
	tp, err := tracing.NewTracerProvider(ctx, s.config.TracingServiceName, s.config.TracingOTLPEndpoint)
	if err != nil {
		return fmt.Errorf("init tracer: %w", err)
	}

	// Dependencies
	userConn, err := dialGRPC(s.config.UserServiceGRPCAddr)
	if err != nil {
		return fmt.Errorf("create user gRPC connection: %w", err)
	}
	defer func() {
		if err := userConn.Close(); err != nil {
			s.logger.Error("close connection ")
		}
	}()

	authConn, err := dialGRPC(s.config.AuthServiceGRPCAddr)
	if err != nil {
		return fmt.Errorf("create auth gRPC connection: %w", err)
	}
	defer func() {
		if err := authConn.Close(); err != nil {
			s.logger.Error("close connection ")
		}
	}()

	fileConn, err := dialGRPC(s.config.FileServiceGRPCAddr)
	if err != nil {
		return fmt.Errorf("create file gRPC connection: %w", err)
	}
	defer func() {
		if err := fileConn.Close(); err != nil {
			s.logger.Error("close connection ")
		}
	}()

	notifConn, err := dialGRPC(s.config.NotificaitonServiceGRPCAddr)
	if err != nil {
		return fmt.Errorf("create notification gRPC connection: %w", err)
	}
	defer func() {
		if err := notifConn.Close(); err != nil {
			s.logger.Error("close connection ")
		}
	}()

	grpcAPIServer := s.newAPIServer(userConn, authConn, fileConn, notifConn)

	// gRPC server
	grpcServer := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
	)
	pb.RegisterApiGatewayServer(grpcServer, grpcAPIServer)
	reflection.Register(grpcServer)

	grpcAddr := ":" + s.config.GrpcServerPort
	lis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", grpcAddr, err)
	}

	// REST gateway
	restConn, err := dialGRPC("localhost:" + s.config.GrpcServerPort)
	if err != nil {
		return fmt.Errorf("create gateway client client: %w", err)
	}
	defer func() {
		if err := restConn.Close(); err != nil {
			s.logger.Error("close connection ")
		}
	}()

	jwtHandler, err := gateway.NewJwtHandler(s.config)
	if err != nil {
		return fmt.Errorf("create jwt handler: %w", err)
	}

	gwMux := runtime.NewServeMux(
		gateway.CookieSetter(),
		gateway.CookieGetter(),
		runtime.WithErrorHandler(gateway.ProblemErrorHandler),
		gateway.WithIdentityMetadata(),
		gateway.BlockMetadataSpoofing(),
		gateway.WithRouteSpanName(),
	)
	if err := pb.RegisterApiGatewayHandler(ctx, gwMux, restConn); err != nil {
		return fmt.Errorf("register gateway handler: %w", err)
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

	gwServer := &http.Server{
		Addr:    ":" + s.config.RestServerPort,
		Handler: rootHandler,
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
		if err := gwServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("rest server error: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		rateLimiter.RunCleanup(gctx)
		return nil
	})

	g.Go(func() error {
		<-gctx.Done()
		s.shutdown(gwServer, grpcServer, tp)
		return nil
	})

	return g.Wait()
}

func (s *Server) shutdown(gwServer *http.Server, grpcServer *grpc.Server, tp *sdktrace.TracerProvider) {
	s.logger.Info("gracefully shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), s.config.GracefulShutdownTimeout)
	defer cancel()

	if err := gwServer.Shutdown(ctx); err != nil {
		s.logger.Error("failed to shut down REST server", "err", err)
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

func (s *Server) newAPIServer(
	userConn *grpc.ClientConn,
	authConn *grpc.ClientConn,
	fileConn *grpc.ClientConn,
	notifConn *grpc.ClientConn,
) pb.ApiGatewayServer {
	userClient := user.NewGRPCClient(userPb.NewUserClient(userConn), s.logger)
	userPingHandler := ping.NewHandler(userClient)
	userStorageHandler := storage.NewHandler(userClient)

	authClient := auth.NewGRPCClient(authPb.NewAuthClient(authConn), s.logger)
	authRegisterHandler := register.NewHandler(authClient)
	authLoginHandler := login.NewHandler(authClient)
	authRefreshHandler := refresh.NewHandler(authClient)
	authVerifyRegistrationHandler := verifyregistration.NewHandler(authClient)
	authVerifyOtpHandler := verifyotp.NewHandler(authClient)
	authChangePasswordHandler := changePassword.NewHandler(authClient)
	authForgotPasswordHandler := forgotPassword.NewHandler(authClient)
	authResetPasswordHandler := resetPassword.NewHandler(authClient)
	authSignOutHandler := logout.NewHandler(authClient)
	authRequestMagicLinkHandler := requestmagiclink.NewHandler(authClient)
	authMagicLinkSignInHandler := magiclinksignin.NewHandler(authClient)

	fileClient := fileclient.NewGRPCClient(filePb.NewFileClient(fileConn), s.logger)
	fileHandler := filehandler.NewHandler(fileClient)
	folderHandler := folderhandler.NewHandler(fileClient)

	notifClient := notification.NewGRPCClient(notifPb.NewNotificationClient(notifConn))

	return gatewaygrpc.NewServer(&gatewaygrpc.Handlers{
		UserPingHandler:               userPingHandler,
		AuthRegisterHandler:           authRegisterHandler,
		AuthLoginHandler:              authLoginHandler,
		AuthRefreshHandler:            authRefreshHandler,
		AuthVerifyRegistrationHandler: authVerifyRegistrationHandler,
		AuthVerifyOtpHandler:          authVerifyOtpHandler,
		AuthChangePasswordHandler:     authChangePasswordHandler,
		FileHandler:                   fileHandler,
		FolderHandler:                 folderHandler,
		UserStorageHandler:            userStorageHandler,
		AuthForgotPasswordHandler:     authForgotPasswordHandler,
		AuthResetPasswordHandler:      authResetPasswordHandler,
		AuthSignOutHandler:            authSignOutHandler,
		AuthRequestMagicLinkHandler:   authRequestMagicLinkHandler,
		AuthMagicLinkSignInHandler:    authMagicLinkSignInHandler,
		NotificationClient:            notifClient,
	})
}

// dialGRPC creates a client connection with OpenTelemetry instrumentation: every
// outgoing RPC gets a CLIENT span and the trace context is injected into the
// gRPC metadata (traceparent), so downstream services can continue the trace.
func dialGRPC(addr string) (*grpc.ClientConn, error) {
	return grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
	)
}
