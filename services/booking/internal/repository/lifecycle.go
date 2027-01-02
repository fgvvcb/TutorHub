package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"tutorhub/booking/internal/booking"
)

const bookingSelect = `
	SELECT id, student_id, tutor_id, subject_id, subject_name_snapshot,
	       tutor_name_snapshot, status, price_minor, currency, starts_at,
	       ends_at, pending_expires_at, created_at, updated_at,
	       cancelled_by, cancellation_reason
	FROM bookings
`

func scanDetails(row pgx.Row) (booking.Details, error) {
	var b booking.Details
	err := row.Scan(
		&b.ID, &b.StudentID, &b.TutorID, &b.Subject.ID, &b.Subject.Name,
		&b.TutorName, &b.Status, &b.Price.AmountMinor, &b.Price.Currency,
		&b.StartsAt, &b.EndsAt, &b.PendingExpiresAt, &b.CreatedAt, &b.UpdatedAt,
		&b.CancelledBy, &b.CancellationReason,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return b, booking.ErrBookingNotFound
	}
	return b, err
}

func participantFilter(p booking.Participant) (string, uuid.UUID) {
	if p.TutorID != uuid.Nil {
		return " WHERE tutor_id = $1", p.TutorID
	}
	return " WHERE student_id = $1", p.UserID
}

func (r *BookingRepository) FindBooking(
	ctx context.Context, p booking.Participant, id uuid.UUID,
) (booking.Details, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	filter, owner := participantFilter(p)
	query := bookingSelect + filter + " AND id = $2"
	return scanDetails(r.db.QueryRow(ctx, query, owner, id))
}

func (r *BookingRepository) ListBookings(
	ctx context.Context, p booking.Participant, limit, offset int,
) ([]booking.Details, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	filter, owner := participantFilter(p)
	query := bookingSelect + filter + " ORDER BY starts_at DESC, id DESC LIMIT $2 OFFSET $3"
	rows, err := r.db.Query(ctx, query, owner, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]booking.Details, 0, limit)
	for rows.Next() {
		b, err := scanDetails(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, b)
	}
	return items, rows.Err()
}

func (r *BookingRepository) ChangeStatus(
	ctx context.Context, c booking.Change,
) (booking.Details, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	var result booking.Details
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		filter, owner := participantFilter(c.Actor)
		query := bookingSelect + filter + " AND id = $2 FOR UPDATE"
		b, err := scanDetails(tx.QueryRow(ctx, query, owner, c.ID))
		if err != nil {
			return err
		}

		var now time.Time
		if err := tx.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&now); err != nil {
			return err
		}
		result, err = persistTransition(ctx, tx, b, c.Target, now, &c.Actor.UserID, c.Reason, c.CorrelationID)
		return err
	})
	return result, err
}

func persistTransition(
	ctx context.Context, tx pgx.Tx, b booking.Details, target booking.Status,
	now time.Time, actor *uuid.UUID, reason, correlationID string,
) (booking.Details, error) {
	if err := b.CheckTransition(target, now); err != nil {
		return b, err
	}

	from := b.Status
	b.Status = target
	b.UpdatedAt = now.UTC()
	if target == booking.StatusCancelled {
		b.CancelledBy = actor
		if reason != "" {
			b.CancellationReason = &reason
		}
	}

	tag, err := tx.Exec(ctx, `
		UPDATE bookings
		SET status = $2, updated_at = $3, cancelled_by = $4, cancellation_reason = $5
		WHERE id = $1 AND status = $6`,
		b.ID, target, b.UpdatedAt, b.CancelledBy, b.CancellationReason, from)
	if err != nil {
		return b, fmt.Errorf("update booking: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return b, booking.ErrTransition
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO booking_history
			(booking_id, from_status, to_status, actor_id, reason, created_at)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6)`,
		b.ID, from, target, actor, reason, b.UpdatedAt)
	if err != nil {
		return b, fmt.Errorf("record booking history: %w", err)
	}

	payload := booking.NewEventPayload(b.CreatedSnapshot, b.TutorName, &from, actor, b.UpdatedAt)
	event := "booking." + strings.ToLower(string(target))
	if err := insertBookingEvent(ctx, tx, event, payload, correlationID); err != nil {
		return b, err
	}
	return b, nil
}

func (r *BookingRepository) ProcessDue(ctx context.Context, target booking.Status, limit int) (int, error) {
	var query string
	switch target {
	case booking.StatusExpired:
		query = bookingSelect + `
			WHERE status = 'PENDING' AND pending_expires_at <= $1
			ORDER BY pending_expires_at, id LIMIT $2 FOR UPDATE SKIP LOCKED`
	case booking.StatusCompleted:
		query = bookingSelect + `
			WHERE status = 'CONFIRMED' AND ends_at <= $1
			ORDER BY ends_at, id LIMIT $2 FOR UPDATE SKIP LOCKED`
	default:
		return 0, booking.ErrTransition
	}

	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	var count int
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		var now time.Time
		if err := tx.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&now); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, query, now, limit)
		if err != nil {
			return err
		}
		items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (booking.Details, error) {
			return scanDetails(row)
		})
		if err != nil {
			return err
		}
		for _, b := range items {
			_, err := persistTransition(ctx, tx, b, target, now, nil, "", uuid.NewString())
			if err != nil {
				return err
			}
		}
		count = len(items)
		return nil
	})
	if err != nil {
		return 0, err
	}
	return count, nil
}
