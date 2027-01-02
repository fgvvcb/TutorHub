package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"tutorhub/booking/internal/outbox"
)

type OutboxRepository struct {
	db *pgxpool.Pool
}

func NewOutboxRepository(db *pgxpool.Pool) *OutboxRepository {
	return &OutboxRepository{db: db}
}

func (r *OutboxRepository) Claim(ctx context.Context) (*outbox.Event, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	const query = `
		WITH candidate AS (
			SELECT e.id
			FROM outbox_events e
			WHERE e.aggregate_type = 'booking'
			  AND e.published_at IS NULL AND e.available_at <= now()
			  AND NOT EXISTS (
				SELECT 1 FROM outbox_events prev
				WHERE prev.aggregate_type = 'booking'
				  AND prev.aggregate_id = e.aggregate_id
				  AND prev.published_at IS NULL
				  AND prev.delivery_order < e.delivery_order
			  )
			ORDER BY e.available_at, e.delivery_order
			LIMIT 1 FOR UPDATE OF e SKIP LOCKED
		), claimed AS (
			UPDATE outbox_events e
			SET attempts = attempts + 1, available_at = now() + interval '45 seconds'
			FROM candidate c WHERE e.id = c.id
			RETURNING e.*
		)
		SELECT e.id, e.event_type, e.event_version, e.aggregate_id, e.occurred_at,
		       e.correlation_id, e.payload, e.attempts, COALESCE(b.tutor_name_snapshot, '')
		FROM claimed e LEFT JOIN bookings b ON b.id = e.aggregate_id
	`
	var e outbox.Event
	err := r.db.QueryRow(ctx, query).Scan(
		&e.ID, &e.Type, &e.Version, &e.AggregateID, &e.OccurredAt,
		&e.CorrelationID, &e.Payload, &e.Attempt, &e.TutorName,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *OutboxRepository) Finish(ctx context.Context, e *outbox.Event, retryAfter time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	const query = `
		UPDATE outbox_events
		SET published_at = CASE WHEN $3::bigint = 0 THEN clock_timestamp() END,
		    available_at = now() + $3::bigint * interval '1 millisecond'
		WHERE id = $1 AND attempts = $2 AND published_at IS NULL
	`
	tag, err := r.db.Exec(ctx, query, e.ID, e.Attempt, retryAfter.Milliseconds())
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return errors.New("outbox claim superseded")
	}
	return nil
}
