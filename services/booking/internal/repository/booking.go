package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"tutorhub/booking/internal/availability"
	"tutorhub/booking/internal/booking"
)

type BookingRepository struct {
	db *pgxpool.Pool
}

func NewBookingRepository(
	db *pgxpool.Pool,
) *BookingRepository {
	return &BookingRepository{
		db: db,
	}
}

func (r *BookingRepository) Create(
	ctx context.Context,
	command booking.CreateCommand,
) (*booking.CreateResult, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin booking transaction: %w", err)
	}

	defer func() {
		rollbackCtx, cancel := context.WithTimeout(
			context.Background(),
			2*time.Second,
		)
		defer cancel()

		_ = tx.Rollback(rollbackCtx)
	}()

	b := command.Booking

	if err := lockIdempotencyKey(
		ctx,
		tx,
		b.StudentID,
		command.IdempotencyKey,
	); err != nil {
		return nil, err
	}

	existing, err := findBookingResult(
		ctx,
		tx,
		b.StudentID,
		command.IdempotencyKey,
		command.RequestHash,
	)
	if err != nil {
		return nil, err
	}

	if existing != nil {
		return existing, nil
	}

	const scheduleLock = `
		SELECT pg_advisory_xact_lock(
			hashtextextended($1::text, 0)
		)
	`

	if _, err := tx.Exec(
		ctx,
		scheduleLock,
		b.TutorID.String(),
	); err != nil {
		return nil, fmt.Errorf("lock tutor schedule: %w", err)
	}

	rules, err := loadRules(
		ctx,
		tx,
		b.TutorID,
		b.StartsAt,
		b.EndsAt,
	)
	if err != nil {
		return nil, err
	}

	exceptions, err := loadExceptions(
		ctx,
		tx,
		b.TutorID,
		b.StartsAt,
		b.EndsAt,
	)
	if err != nil {
		return nil, err
	}

	available, err := availability.IsIntervalAvailable(
		availability.Schedule{
			Rules:      rules,
			Exceptions: exceptions,
		},
		b.StartsAt,
		b.EndsAt,
	)
	if err != nil {
		return nil, err
	}

	if !available {
		return nil, booking.ErrTimeConflict
	}

	var now time.Time

	if err := tx.QueryRow(
		ctx,
		"SELECT clock_timestamp()",
	).Scan(&now); err != nil {
		return nil, fmt.Errorf("get booking timestamp: %w", err)
	}

	expiration, err := booking.PendingExpiration(
		now,
		b.StartsAt,
		command.PendingTTL,
		command.MinLead,
	)
	if err != nil {
		return nil, err
	}

	b.PendingExpiresAt = expiration

	if err := insertBooking(ctx, tx, b); err != nil {
		return nil, err
	}

	if err := insertBookingHistory(ctx, tx, b); err != nil {
		return nil, err
	}

	snapshot := booking.NewCreatedSnapshot(b)

	body, err := json.Marshal(snapshot)
	if err != nil {
		return nil, fmt.Errorf("marshal booking snapshot: %w", err)
	}

	if err := insertBookingEvent(
		ctx,
		tx,
		b,
		body,
		command.CorrelationID,
	); err != nil {
		return nil, err
	}

	result, err := saveBookingResult(
		ctx,
		tx,
		command,
		body,
	)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit booking: %w", err)
	}

	return result, nil
}

func insertBooking(
	ctx context.Context,
	tx pgx.Tx,
	b booking.Booking,
) error {
	const query = `
		INSERT INTO bookings (
			id,
			student_id,
			tutor_id,
			subject_id,
			status,
			starts_at,
			ends_at,
			price_minor,
			currency,
			subject_name_snapshot,
			tutor_name_snapshot,
			pending_expires_at
		)
		VALUES (
			$1, $2, $3, $4,
			$5, $6, $7, $8,
			$9, $10, $11, $12
		)
	`

	_, err := tx.Exec(
		ctx,
		query,
		b.ID,
		b.StudentID,
		b.TutorID,
		b.SubjectID,
		b.Status,
		b.StartsAt,
		b.EndsAt,
		b.PriceMinor,
		b.Currency,
		b.SubjectName,
		b.TutorName,
		b.PendingExpiresAt,
	)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) &&
			pgErr.Code == "23P01" &&
			pgErr.ConstraintName == "bookings_no_tutor_overlap" {
			return booking.ErrTimeConflict
		}

		return fmt.Errorf("insert booking: %w", err)
	}

	return nil
}

func insertBookingHistory(
	ctx context.Context,
	tx pgx.Tx,
	b booking.Booking,
) error {
	const query = `
		INSERT INTO booking_history (
			booking_id,
			from_status,
			to_status,
			actor_id
		)
		VALUES ($1, NULL, $2, $3)
	`

	_, err := tx.Exec(
		ctx,
		query,
		b.ID,
		b.Status,
		b.StudentID,
	)

	if err != nil {
		return fmt.Errorf("insert booking history: %w", err)
	}

	return nil
}

func insertBookingEvent(
	ctx context.Context,
	tx pgx.Tx,
	b booking.Booking,
	body []byte,
	correlationID string,
) error {
	const query = `
		INSERT INTO outbox_events (
			aggregate_type,
			aggregate_id,
			event_type,
			event_version,
			payload,
			correlation_id
		)
		VALUES (
			'booking',
			$1,
			'booking.created',
			1,
			$2::jsonb,
			$3
		)
	`

	_, err := tx.Exec(
		ctx,
		query,
		b.ID,
		body,
		correlationID,
	)

	if err != nil {
		return fmt.Errorf("insert booking outbox event: %w", err)
	}

	return nil
}
