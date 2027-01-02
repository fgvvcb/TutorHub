package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"tutorhub/booking/internal/auth"
	"tutorhub/booking/internal/availability"
	"tutorhub/booking/internal/booking"
	"tutorhub/booking/internal/client"
	"tutorhub/booking/internal/config"
	"tutorhub/booking/internal/database"
	"tutorhub/booking/internal/handler"
	"tutorhub/booking/internal/kafka"
	"tutorhub/booking/internal/outbox"
	"tutorhub/booking/internal/repository"
	"tutorhub/booking/internal/server"
	"tutorhub/booking/internal/worker"
)

func main() {
	logger := slog.New(
		slog.NewJSONHandler(os.Stdout, nil),
	)

	logger = logger.With("service", "booking")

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

	verifier, err := auth.NewVerifier(cfg.JWT)
	if err != nil {
		return fmt.Errorf("create JWT verifier: %w", err)
	}

	tutorClient := client.NewTutorClient(cfg.TutorURL)

	availabilityRepo := repository.NewAvailabilityRepository(db)

	bookingRepo := repository.NewBookingRepository(db)

	availabilityUseCase := availability.NewUseCase(
		availabilityRepo,
	)

	slotsUseCase := availability.NewSlotsUseCase(
		availabilityRepo,
		tutorClient,
		cfg.Booking.MinLead,
	)

	bookingUseCase := booking.NewUseCase(
		bookingRepo,
		tutorClient,
		bookingRepo,
		booking.Policy{
			PendingTTL: cfg.Booking.PendingTTL,
			MinLead:    cfg.Booking.MinLead,
			RateLimit:  cfg.Booking.RateLimit,
		},
	)

	availabilityHandler := handler.NewAvailabilityHandler(
		availabilityUseCase,
		tutorClient,
	)

	slotsHandler := handler.NewSlotsHandler(slotsUseCase)

	bookingHandler := handler.NewBookingHandler(bookingUseCase)

	lifecycleUseCase := booking.NewLifecycleUseCase(bookingRepo)
	lifecycleHandler := handler.NewLifecycleHandler(lifecycleUseCase, tutorClient)

	healthHandler := handler.NewHealthHandler(db)

	router := server.NewRouter(server.RouterDeps{
		Logger:       logger,
		Health:       healthHandler,
		Availability: availabilityHandler,
		Slots:        slotsHandler,
		Booking:      bookingHandler,
		Lifecycle:    lifecycleHandler,
		Verifier:     verifier,
	})

	srv := server.New(cfg.HTTPPort, router, logger)

	producer, err := kafka.NewProducer(os.Getenv("KAFKA_BROKERS"))
	if err != nil {
		return fmt.Errorf("create Kafka producer: %w", err)
	}
	defer producer.Close()

	publisher := outbox.NewPublisher(repository.NewOutboxRepository(db), producer, logger)
	lifecycleWorker := worker.NewLifecycleWorker(bookingRepo, logger)
	workerCtx, cancelWorker := context.WithCancel(ctx)
	published := make(chan struct{})
	go func() {
		defer close(published)
		publisher.Run(workerCtx)
	}()

	done := make(chan struct{})
	go func() {
		defer close(done)
		lifecycleWorker.Run(workerCtx)
	}()

	err = srv.Run(ctx)
	cancelWorker()
	<-done
	<-published
	return err
}
