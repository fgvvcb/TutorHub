package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"tutorhub/booking/internal/availability"
)

func (r *AvailabilityRepository) LoadSchedule(
	ctx context.Context,
	tutorID uuid.UUID,
	from time.Time,
	to time.Time,
) (availability.Schedule, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	})
	if err != nil {
		return availability.Schedule{},
			fmt.Errorf("begin schedule transaction: %w", err)
	}

	defer func() {
		rollbackCtx, cancel := context.WithTimeout(
			context.Background(),
			2*time.Second,
		)
		defer cancel()

		_ = tx.Rollback(rollbackCtx)
	}()

	rules, err := loadRules(ctx, tx, tutorID, from, to)
	if err != nil {
		return availability.Schedule{}, err
	}

	exceptions, err := loadExceptions(ctx, tx, tutorID, from, to)
	if err != nil {
		return availability.Schedule{}, err
	}

	occupied, err := loadOccupiedIntervals(
		ctx,
		tx,
		tutorID,
		from,
		to,
	)
	if err != nil {
		return availability.Schedule{}, err
	}

	exceptions = append(exceptions, occupied...)

	if err := tx.Commit(ctx); err != nil {
		return availability.Schedule{},
			fmt.Errorf("commit schedule transaction: %w", err)
	}

	return availability.Schedule{
		Rules:      rules,
		Exceptions: exceptions,
	}, nil
}

func loadRules(
	ctx context.Context,
	tx pgx.Tx,
	tutorID uuid.UUID,
	from time.Time,
	to time.Time,
) ([]availability.Rule, error) {
	const query = `
		SELECT
			tutor_id,
			weekday,
			TO_CHAR(local_start, 'HH24:MI'),
			TO_CHAR(local_end, 'HH24:MI'),
			timezone,
			valid_from,
			valid_until
		FROM availability_rules
		WHERE tutor_id = $1
		  AND valid_from <= $3::date
		  AND (
		      valid_until IS NULL
		      OR valid_until >= $2::date
		  )
		ORDER BY weekday, local_start
	`

	fromDate := from.UTC().AddDate(0, 0, -1)
	toDate := to.UTC().AddDate(0, 0, 1)

	rows, err := tx.Query(
		ctx,
		query,
		tutorID,
		fromDate,
		toDate,
	)
	if err != nil {
		return nil, fmt.Errorf("load availability rules: %w", err)
	}
	defer rows.Close()

	rules := make([]availability.Rule, 0)

	for rows.Next() {
		var rule availability.Rule

		if err := rows.Scan(
			&rule.TutorID,
			&rule.Weekday,
			&rule.LocalStart,
			&rule.LocalEnd,
			&rule.Timezone,
			&rule.ValidFrom,
			&rule.ValidUntil,
		); err != nil {
			return nil, fmt.Errorf("scan availability rule: %w", err)
		}

		rules = append(rules, rule)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate availability rules: %w", err)
	}

	return rules, nil
}

func loadExceptions(
	ctx context.Context,
	tx pgx.Tx,
	tutorID uuid.UUID,
	from time.Time,
	to time.Time,
) ([]availability.Exception, error) {
	const query = `
		SELECT
			id,
			tutor_id,
			starts_at,
			ends_at,
			kind
		FROM availability_exceptions
		WHERE tutor_id = $1
		  AND starts_at < $3
		  AND ends_at > $2
		ORDER BY starts_at, ends_at
	`

	rows, err := tx.Query(ctx, query, tutorID, from, to)
	if err != nil {
		return nil, fmt.Errorf("load availability exceptions: %w", err)
	}
	defer rows.Close()

	exceptions := make([]availability.Exception, 0)

	for rows.Next() {
		var exception availability.Exception

		if err := rows.Scan(
			&exception.ID,
			&exception.TutorID,
			&exception.StartsAt,
			&exception.EndsAt,
			&exception.Kind,
		); err != nil {
			return nil, fmt.Errorf("scan availability exception: %w", err)
		}

		exceptions = append(exceptions, exception)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate availability exceptions: %w", err)
	}

	return exceptions, nil
}

func loadOccupiedIntervals(
	ctx context.Context,
	tx pgx.Tx,
	tutorID uuid.UUID,
	from time.Time,
	to time.Time,
) ([]availability.Exception, error) {
	const query = `
		SELECT
			starts_at,
			ends_at
		FROM bookings
		WHERE tutor_id = $1
		  AND status IN ('PENDING', 'CONFIRMED')
		  AND tstzrange(starts_at, ends_at, '[)')
		      && tstzrange($2, $3, '[)')
		ORDER BY starts_at
	`

	rows, err := tx.Query(ctx, query, tutorID, from, to)
	if err != nil {
		return nil, fmt.Errorf("load occupied intervals: %w", err)
	}
	defer rows.Close()

	occupied := make([]availability.Exception, 0)

	for rows.Next() {
		interval := availability.Exception{
			TutorID: tutorID,
			Kind:    availability.KindUnavailable,
		}

		if err := rows.Scan(
			&interval.StartsAt,
			&interval.EndsAt,
		); err != nil {
			return nil, fmt.Errorf("scan occupied interval: %w", err)
		}

		occupied = append(occupied, interval)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate occupied intervals: %w", err)
	}

	return occupied, nil
}
