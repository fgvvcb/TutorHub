package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"tutorhub/identity/internal/config"
	"tutorhub/identity/internal/database"
	"tutorhub/identity/internal/handler"
	"tutorhub/identity/internal/server"
)

func main() {
	logger := slog.New(
		slog.NewJSONHandler(os.Stdout, nil),
	).With("service", "identity")

	if err := run(logger); err != nil {
		logger.Error("application stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	db, err := database.NewPostgres(ctx, cfg.Postgres)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer db.Close()

	logger.Info("connected to PostgreSQL")

	healthHandler := handler.NewHealthHandler(db)

	router := server.NewRouter(logger, healthHandler)

	srv := server.New(cfg.HTTPPort, router, logger)

	return srv.Run(ctx)
}
