package startup

import (
	"api-gateway/internal/application/auth/login"
	"api-gateway/internal/application/auth/logout"
	"api-gateway/internal/application/auth/refresh"
	"api-gateway/internal/application/user/ping"
	"api-gateway/internal/application/user/storage"
	"api-gateway/internal/infrastructure/clients/auth"
	"api-gateway/internal/infrastructure/clients/notification"
	"api-gateway/internal/infrastructure/clients/user"

	gatewaygrpc "api-gateway/internal/api/grpc"
	changePassword "api-gateway/internal/application/auth/change_password"
	forgotPassword "api-gateway/internal/application/auth/forgot_password"
	magiclinksignin "api-gateway/internal/application/auth/magic_link_sign_in"
	register "api-gateway/internal/application/auth/register"
	requestmagiclink "api-gateway/internal/application/auth/request_magic_link"
	resetPassword "api-gateway/internal/application/auth/reset_password"
	verifyotp "api-gateway/internal/application/auth/verify-otp"
	verifyregistration "api-gateway/internal/application/auth/verify_registration"
	filehandler "api-gateway/internal/application/file/file"
	folderhandler "api-gateway/internal/application/file/folder"
	sharinggroup "api-gateway/internal/application/sharing/group"
	fileclient "api-gateway/internal/infrastructure/clients/file"
	sharingclient "api-gateway/internal/infrastructure/clients/sharing"

	pb "proto/api-gateway"
	authPb "proto/auth"
	filePb "proto/file"
	notifPb "proto/notification"
	sharingPb "proto/sharing"
	userPb "proto/user"
)

func (s *Server) newAPIServer(conns *serviceConns) pb.ApiGatewayServer {
	userClient := user.NewGRPCClient(userPb.NewUserClient(conns.user), s.logger)
	userPingHandler := ping.NewHandler(userClient)
	userStorageHandler := storage.NewHandler(userClient)

	authClient := auth.NewGRPCClient(authPb.NewAuthClient(conns.auth), s.logger)
	authRegisterHandler := register.NewHandler(authClient)
	authLoginHandler := login.NewHandler(authClient)
	authRefreshHandler := refresh.NewHandler(authClient, s.config.CookieSecure)
	authVerifyRegistrationHandler := verifyregistration.NewHandler(authClient)
	authVerifyOtpHandler := verifyotp.NewHandler(authClient)
	authChangePasswordHandler := changePassword.NewHandler(authClient)
	authForgotPasswordHandler := forgotPassword.NewHandler(authClient)
	authResetPasswordHandler := resetPassword.NewHandler(authClient)
	authSignOutHandler := logout.NewHandler(authClient)
	authRequestMagicLinkHandler := requestmagiclink.NewHandler(authClient)
	authMagicLinkSignInHandler := magiclinksignin.NewHandler(authClient)

	fileClient := fileclient.NewGRPCClient(filePb.NewFileClient(conns.file), s.logger)
	fileHandler := filehandler.NewHandler(fileClient)
	folderHandler := folderhandler.NewHandler(fileClient)

	notifClient := notification.NewGRPCClient(notifPb.NewNotificationClient(conns.notification))

	sharingClient := sharingclient.NewGRPCClient(sharingPb.NewSharingClient(conns.sharing), s.logger)
	groupHandler := sharinggroup.NewHandler(sharingClient)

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
		GroupHandler:                  groupHandler,
		NotificationClient:            notifClient,
	})
}
