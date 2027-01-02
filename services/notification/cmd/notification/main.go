package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"tutorhub/notification/internal/config"
	"tutorhub/notification/internal/database"
	"tutorhub/notification/internal/handler"
	"tutorhub/notification/internal/server"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", "notification")
	slog.SetDefault(logger)

	if err := run(logger); err != nil {
		logger.Error("application stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	db, err := database.NewPostgres(ctx, cfg.Postgres)
	if err != nil {
		return fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	defer db.Close()

	logger.Info("connected to PostgreSQL")

	health := handler.NewHealthHandler(db)
	router := server.NewRouter(health)
	srv := server.New(cfg.HTTPPort, router, logger)

	return srv.Run(ctx)
}
