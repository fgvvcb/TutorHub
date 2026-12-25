package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"tutorhub/identity/internal/auth"
	"tutorhub/identity/internal/config"
	"tutorhub/identity/internal/database"
	"tutorhub/identity/internal/handler"
	"tutorhub/identity/internal/repository"
	"tutorhub/identity/internal/server"
	"tutorhub/identity/internal/user"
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
		return fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	defer db.Close()

	logger.Info("connected to PostgreSQL")

	jwtManager, err := auth.NewJWTManager(cfg.JWT)
	if err != nil {
		return fmt.Errorf("initialize JWT manager: %w", err)
	}

	passwordHasher := auth.NewPasswordHasher()

	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(db)

	userUseCase := user.NewUseCase(
		userRepo,
		sessionRepo,
		passwordHasher,
		jwtManager,
		cfg.JWT.RefreshTTL,
	)

	userHandler := handler.NewUserHandler(userUseCase)
	sessionHandler := handler.NewSessionHandler(userUseCase)
	healthHandler := handler.NewHealthHandler(db)

	router := server.NewRouter(
		logger,
		healthHandler,
		userHandler,
		sessionHandler,
		jwtManager,
	)

	srv := server.New(cfg.HTTPPort, router, logger)

	return srv.Run(ctx)
}
