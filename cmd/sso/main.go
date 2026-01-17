package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/vadimysta/sso/internal/app"
	"github.com/vadimysta/sso/internal/config"
	"github.com/vadimysta/sso/internal/lib/logger/sl"
	"github.com/vadimysta/sso/internal/logger"
)

func main() {

	cfg := config.MustLoad()

	log.Println("Configs initialized successfully", sl.Env(cfg.Env))

	logger := logger.SetupLogger(cfg)

	logger.Info("The logger has been successfully initialized")

	application := app.New(logger, cfg.GRPC.Port, cfg.Auth.TokenTTL, cfg)

	go application.MustRun()

	stop := make(chan os.Signal, 1)

	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)

	<-stop

	application.Stop()

	logger.Info("Application stopped gracefully")

}