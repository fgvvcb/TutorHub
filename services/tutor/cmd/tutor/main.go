package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"tutorhub/tutor/internal/auth"
	"tutorhub/tutor/internal/cache"
	"tutorhub/tutor/internal/config"
	"tutorhub/tutor/internal/database"
	"tutorhub/tutor/internal/handler"
	"tutorhub/tutor/internal/repository"
	"tutorhub/tutor/internal/server"
	"tutorhub/tutor/internal/tutor"
)

func main() {
	logger := slog.New(
		slog.NewJSONHandler(os.Stdout, nil),
	)

	logger = logger.With("service", "tutor")

	slog.SetDefault(logger)

	if err := run(logger); err != nil {
		logger.Error("application stopped",
			"error", err,
		)

		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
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

	redisClient := database.NewRedis(cfg.Redis)
	defer redisClient.Close()

	logger.Info("Redis cache client initialized")

	verifier, err := auth.NewVerifier(cfg.JWT)
	if err != nil {
		return fmt.Errorf("create JWT verifier: %w", err)
	}

	tutorRepo := repository.NewTutorRepository(db)

	subjectRepo := repository.NewSubjectRepository(db)

	searchRepo := repository.NewSearchRepository(db)

	cacheVersionRepo := repository.NewCacheVersionRepository(db)

	tutorUseCase := tutor.NewUseCase(
		tutorRepo,
		subjectRepo,
	)

	searchUseCase := tutor.NewSearchUseCase(searchRepo)

	redisCache := cache.NewRedisCache(redisClient)

	tutorCache := cache.NewTutorCache(
		tutorUseCase,
		searchUseCase,
		redisCache,
		cacheVersionRepo,
		logger,
		cfg.Cache,
	)

	tutorHandler := handler.NewTutorHandler(tutorCache)

	subjectHandler := handler.NewSubjectHandler(tutorUseCase)

	searchHandler := handler.NewSearchHandler(tutorCache)

	ownProfileHandler := handler.NewOwnProfileHandler(tutorUseCase)

	healthHandler := handler.NewHealthHandler(db)

	router := server.NewRouter(server.RouterDeps{
		Logger:     logger,
		Health:     healthHandler,
		Tutor:      tutorHandler,
		Subject:    subjectHandler,
		Search:     searchHandler,
		OwnProfile: ownProfileHandler,
		Verifier:   verifier,
	})

	srv := server.New(cfg.HTTPPort, router, logger)

	return srv.Run(ctx)
}
