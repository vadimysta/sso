package app

import (
	"fmt"
	"log/slog"
	"net"
	"time"
	"context"

	grpcapp "github.com/vadimysta/sso/internal/app/grpc"
	"github.com/vadimysta/sso/internal/config" // Added import
	"github.com/vadimysta/sso/internal/services/auth"
	"github.com/vadimysta/sso/internal/storage/postgres" // Added import
)

type App struct {
	log        *slog.Logger
	gRPCServer *grpcapp.App
	port       int
}

func New(
	log *slog.Logger,
	grpcPort int,
	tokenTTL time.Duration,
	cfg *config.Config, // Added cfg parameter
) *App {
	// Initialize storage
	storageCfg := postgres.Config{
		Host:     cfg.Storage.Host,
		Port:     cfg.Storage.Port,
		User:     cfg.Storage.User,
		Password: cfg.Storage.Password,
		DBName:   cfg.Storage.DBName,
	}

	storage, err := postgres.New(context.Background(), log, storageCfg)
	if err != nil {
		panic(fmt.Sprintf("failed to init storage: %v", err))
	}
	
	authService := auth.New(log, storage, tokenTTL) // Pass storage to auth.New

	grpcApp := grpcapp.New(log, authService, uint(grpcPort))

	return &App{
		log:        log,
		gRPCServer: grpcApp,
		port:       grpcPort,
	}
}

func (a *App) MustRun() {
	if err := a.Run(); err != nil {
		panic(err)
	}
}

func (a *App) Run() error {
	
	const op = "grpcapp.Run"

	log := a.log.With(
		"op", op,
		"port", a.port,
	)

	log.Info("starting gRPC server")

	l, err := net.Listen("tcp", fmt.Sprintf(":%d", a.port))
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	log.Info("grpc server started", "addr", l.Addr().String())

	if err := a.gRPCServer.Serve(l); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (a *App) Stop() {

	const op = "grpcapp.Stop"

	a.log.With("op", op).
		Info("stopping gRPC server", "port", a.port)

	a.gRPCServer.GracefulStop()
}