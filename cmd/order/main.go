package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Izumra/BotConstructor/pkg/logger"

	"github.com/Izumra/order-service-BC/internal/config"
	"github.com/Izumra/order-service-BC/internal/server"
	"github.com/Izumra/order-service-BC/internal/services/orders"
	"github.com/Izumra/order-service-BC/internal/storage/postgres"
)

func main() {
	ctx := context.Background()
	cfg := config.MustLoad()
	logger := logger.SetupLogger(logger.LocalEnv)
	logger.Info("starting order service", slog.Any("config", cfg))

	postgres.MigrationsRoller(ctx, cfg.Storage.AdminCreds, cfg.Storage.MainCreds)
	db := postgres.New(ctx, logger, cfg.Storage.MainCreds)
	uow := postgres.NewUOW(db)

	order := orders.New(logger, db, db, db, db, uow)

	services := server.Services{
		Order: order,
	}

	server := server.New(logger, cfg.GRPC.Port, services)
	errChan := make(chan error, 1)
	server.Run(errChan)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)

	select {
	case err := <-errChan:
		logger.Error("application error", slog.Any("cause", err))
		server.Stop()
	case sign := <-stop:
		logger.Info("application stopped", slog.Any("signal", sign))
		server.Stop()
	}
}
