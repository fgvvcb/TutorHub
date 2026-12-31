package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"tutorhub/booking/internal/availability"
)

const queryTimeout = 5 * time.Second

type AvailabilityRepository struct {
	db *pgxpool.Pool
}

func NewAvailabilityRepository(
	db *pgxpool.Pool,
) *AvailabilityRepository {
	return &AvailabilityRepository{
		db: db,
	}
}

func (r *AvailabilityRepository) ReplaceRules(
	ctx context.Context,
	tutorID uuid.UUID,
	rules []availability.Rule,
) error {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin availability transaction: %w", err)
	}

	defer func() {
		rollbackCtx, cancel := context.WithTimeout(
			context.Background(),
			2*time.Second,
		)
		defer cancel()

		_ = tx.Rollback(rollbackCtx)
	}()

	const lockQuery = `
		SELECT pg_advisory_xact_lock(
			hashtextextended($1::text, 0)
		)
	`

	if _, err := tx.Exec(ctx, lockQuery, tutorID.String()); err != nil {
		return fmt.Errorf("lock tutor availability: %w", err)
	}

	const deleteQuery = `
		DELETE FROM availability_rules
		WHERE tutor_id = $1
	`

	if _, err := tx.Exec(ctx, deleteQuery, tutorID); err != nil {
		return fmt.Errorf("delete availability rules: %w", err)
	}

	if len(rules) > 0 {
		if err := insertRules(ctx, tx, rules); err != nil {
			return err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit availability rules: %w", err)
	}

	return nil
}

func insertRules(
	ctx context.Context,
	tx pgx.Tx,
	rules []availability.Rule,
) error {
	const query = `
		INSERT INTO availability_rules (
			tutor_id,
			weekday,
			local_start,
			local_end,
			timezone,
			valid_from,
			valid_until
		)
		VALUES (
			$1,
			$2,
			$3::text::time,
			$4::text::time,
			$5,
			$6,
			$7
		)
	`

	batch := &pgx.Batch{}

	for _, rule := range rules {
		batch.Queue(
			query,
			rule.TutorID,
			rule.Weekday,
			rule.LocalStart,
			rule.LocalEnd,
			rule.Timezone,
			rule.ValidFrom,
			rule.ValidUntil,
		)
	}

	results := tx.SendBatch(ctx, batch)

	if err := results.Close(); err != nil {
		return fmt.Errorf("insert availability rules: %w", err)
	}

	return nil
}

func (r *AvailabilityRepository) CreateException(
	ctx context.Context,
	exception availability.Exception,
) (*availability.Exception, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	const query = `
		INSERT INTO availability_exceptions (
			tutor_id,
			starts_at,
			ends_at,
			kind
		)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`

	err := r.db.QueryRow(
		ctx,
		query,
		exception.TutorID,
		exception.StartsAt,
		exception.EndsAt,
		exception.Kind,
	).Scan(&exception.ID)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) &&
			pgErr.Code == "23505" &&
			pgErr.ConstraintName == "availability_exceptions_unique" {
			return nil, availability.ErrExceptionExists
		}

		return nil, fmt.Errorf("create availability exception: %w", err)
	}

	return &exception, nil
}

func (r *AvailabilityRepository) DeleteException(
	ctx context.Context,
	tutorID uuid.UUID,
	exceptionID uuid.UUID,
) error {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	const query = `
		DELETE FROM availability_exceptions
		WHERE id = $1
		  AND tutor_id = $2
	`

	result, err := r.db.Exec(ctx, query, exceptionID, tutorID)
	if err != nil {
		return fmt.Errorf("delete availability exception: %w", err)
	}

	if result.RowsAffected() == 0 {
		return availability.ErrExceptionNotFound
	}

	return nil
}
