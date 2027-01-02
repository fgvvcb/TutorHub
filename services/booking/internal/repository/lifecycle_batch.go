package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"tutorhub/booking/internal/booking"
)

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
		// Drain the result before executing writes on the same pgx connection.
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
