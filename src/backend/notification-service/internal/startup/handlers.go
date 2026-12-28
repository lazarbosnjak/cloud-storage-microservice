package startup

import (
	"notification-service/internal/api/grpc"
	"notification-service/internal/application/notification"
	getbyuser "notification-service/internal/application/notification/get_by_user"

	pb "proto/notification"
)

func (s *Server) newAPIServer(notifRepo notification.Repository) pb.NotificationServer {
	notifGetByUserHandler := getbyuser.NewHandler(notifRepo)

	return grpc.NewServer(
		notifGetByUserHandler,
	)
}
