package outbox

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

type Store interface {
	Claim(context.Context) (*Event, error)
	Finish(context.Context, *Event, time.Duration) error
}

type Sender interface {
	Send(ctx context.Context, topic, key string, value []byte) error
}

type Publisher struct {
	store  Store
	sender Sender
	logger *slog.Logger
}

func NewPublisher(store Store, sender Sender, logger *slog.Logger) *Publisher {
	return &Publisher{store: store, sender: sender, logger: logger}
}

func (p *Publisher) Run(ctx context.Context) {
	timer := time.NewTimer(0)
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}

		delay, err := p.publishOne(ctx)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			p.logger.Error("outbox delivery failed", "error", err)
		}
		timer.Reset(delay)
	}
}

func (p *Publisher) publishOne(ctx context.Context) (time.Duration, error) {
	e, err := p.store.Claim(ctx)
	if err != nil {
		return 2 * time.Second, fmt.Errorf("claim event: %w", err)
	}
	if e == nil {
		return time.Second, nil
	}

	body, sendErr := e.Encode()
	if sendErr == nil {
		sendCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		sendErr = p.sender.Send(sendCtx, Topic, e.AggregateID.String(), body)
		cancel()
	}

	var delay time.Duration
	if sendErr != nil {
		delay = retryDelay(e.Attempt)
	}

	finishCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	if err := p.store.Finish(finishCtx, e, delay); err != nil {
		return time.Second, fmt.Errorf("finish event %s: %w", e.ID, err)
	}
	if sendErr != nil {
		return time.Second, fmt.Errorf("event %s attempt %d, retry in %v: %w", e.ID, e.Attempt, delay, sendErr)
	}
	p.logger.Info("booking event published",
		"event_id", e.ID, "event_type", e.Type, "correlation_id", e.CorrelationID)
	return 0, nil
}

func retryDelay(attempt int) time.Duration {
	switch attempt {
	case 1:
		return 5 * time.Second
	case 2:
		return 15 * time.Second
	default:
		return time.Minute
	}
}
