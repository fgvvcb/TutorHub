package repository

import (
	"bytes"
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"tutorhub/booking/internal/booking"
)

type resultReader interface {
	QueryRow(
		ctx context.Context,
		sql string,
		args ...any,
	) pgx.Row
}

func (r *BookingRepository) FindResult(
	ctx context.Context,
	userID uuid.UUID,
	key string,
	hash []byte,
) (*booking.CreateResult, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	return findBookingResult(
		ctx,
		r.db,
		userID,
		key,
		hash,
	)
}

func findBookingResult(
	ctx context.Context,
	db resultReader,
	userID uuid.UUID,
	key string,
	hash []byte,
) (*booking.CreateResult, error) {
	const query = `
		SELECT
			request_hash,
			response_status,
			response_body
		FROM idempotency_keys
		WHERE user_id = $1
		  AND key = $2
		  AND expires_at > clock_timestamp()
	`

	var storedHash []byte

	var result booking.CreateResult

	err := db.QueryRow(
		ctx,
		query,
		userID,
		key,
	).Scan(
		&storedHash,
		&result.StatusCode,
		&result.Body,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("find idempotency result: %w", err)
	}

	if !bytes.Equal(hash, storedHash) {
		return nil, booking.ErrIdempotencyKeyReused
	}

	result.Replayed = true

	return &result, nil
}

func lockIdempotencyKey(
	ctx context.Context,
	tx pgx.Tx,
	userID uuid.UUID,
	key string,
) error {
	const query = `
		SELECT pg_advisory_xact_lock(
			hashtextextended($1::text, 1)
		)
	`

	lockKey := userID.String() + ":" + key

	if _, err := tx.Exec(ctx, query, lockKey); err != nil {
		return fmt.Errorf("lock idempotency key: %w", err)
	}

	return nil
}

func saveBookingResult(
	ctx context.Context,
	tx pgx.Tx,
	command booking.CreateCommand,
	body []byte,
) (*booking.CreateResult, error) {
	const query = `
		INSERT INTO idempotency_keys (
			user_id,
			key,
			request_hash,
			response_status,
			response_body,
			expires_at
		)
		VALUES (
			$1,
			$2,
			$3,
			201,
			$4::jsonb,
			clock_timestamp() + INTERVAL '24 hours'
		)
		ON CONFLICT (user_id, key)
		DO UPDATE SET
			request_hash = EXCLUDED.request_hash,
			response_status = EXCLUDED.response_status,
			response_body = EXCLUDED.response_body,
			expires_at = EXCLUDED.expires_at
		WHERE idempotency_keys.expires_at <= clock_timestamp()
		RETURNING response_status, response_body
	`

	var result booking.CreateResult

	err := tx.QueryRow(
		ctx,
		query,
		command.Booking.StudentID,
		command.IdempotencyKey,
		command.RequestHash,
		body,
	).Scan(
		&result.StatusCode,
		&result.Body,
	)

	if err != nil {
		return nil, fmt.Errorf("save idempotency result: %w", err)
	}

	return &result, nil
}
