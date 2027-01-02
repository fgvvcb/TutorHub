package worker

import (
	"context"
	"log/slog"
	"time"

	"tutorhub/booking/internal/booking"
)

type DueProcessor interface {
	ProcessDue(context.Context, booking.Status, int) (int, error)
}

type LifecycleWorker struct {
	processor DueProcessor
	logger    *slog.Logger
}

func NewLifecycleWorker(processor DueProcessor, logger *slog.Logger) *LifecycleWorker {
	return &LifecycleWorker{processor: processor, logger: logger}
}

func (w *LifecycleWorker) Run(ctx context.Context) {
	const batchSize = 100
	timer := time.NewTimer(0)
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}

		delay := 15 * time.Second
		for _, target := range []booking.Status{booking.StatusExpired, booking.StatusCompleted} {
			if ctx.Err() != nil {
				return
			}
			count, err := w.processor.ProcessDue(ctx, target, batchSize)
			if err != nil {
				if ctx.Err() == nil {
					w.logger.Error("booking lifecycle batch failed", "target", target, "error", err)
				}
				continue
			}
			if count > 0 {
				w.logger.Info("booking lifecycle batch committed", "target", target, "count", count)
			}
			if count == batchSize {
				delay = 100 * time.Millisecond
			}
		}
		timer.Reset(delay)
	}
}
