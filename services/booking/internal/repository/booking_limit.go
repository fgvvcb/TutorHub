package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

func (r *BookingRepository) AllowBooking(
	ctx context.Context,
	userID uuid.UUID,
	limit int,
) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	const query = `
		INSERT INTO booking_rate_limits (
			user_id,
			window_start,
			request_count
		)
		VALUES (
			$1,
			date_trunc('minute', clock_timestamp()),
			1
		)
		ON CONFLICT (user_id)
		DO UPDATE SET
			window_start = EXCLUDED.window_start,

			request_count = CASE
				WHEN booking_rate_limits.window_start
				     = EXCLUDED.window_start
				THEN booking_rate_limits.request_count + 1

				ELSE 1
			END

		RETURNING request_count <= $2
	`

	var allowed bool

	err := r.db.QueryRow(
		ctx,
		query,
		userID,
		limit,
	).Scan(&allowed)

	if err != nil {
		return false, fmt.Errorf("check booking rate limit: %w", err)
	}

	return allowed, nil
}
