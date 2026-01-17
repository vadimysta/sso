package grpcapp

import (
	"log/slog"
	"net"

	authgrpc "github.com/vadimysta/sso/internal/grpc/auth"
	"github.com/vadimysta/sso/internal/services/auth"
	"google.golang.org/grpc"
)

type App struct {
	log        *slog.Logger
	gRPCServer *grpc.Server
	port       uint
}

func New(log *slog.Logger, authService auth.Auth, port uint) *App {

	gRPCServer := grpc.NewServer()

	// Register our gRPC server (waiter) and pass it the business logic service (kitchen)
	authgrpc.Register(gRPCServer, authService)

	return &App{
		log:        log,
		port:       port,
		gRPCServer: gRPCServer,
	}
}

// Serve accepts incoming connections on the listener l.
func (a *App) Serve(l net.Listener) error {
	return a.gRPCServer.Serve(l)
}

// GracefulStop stops the gRPC server gracefully.
func (a *App) GracefulStop() {
	a.gRPCServer.GracefulStop()
}