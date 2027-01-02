package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"tutorhub/tutor/internal/tutor"
)

type SubjectRepository struct {
	db *pgxpool.Pool
}

func NewSubjectRepository(db *pgxpool.Pool) *SubjectRepository {
	return &SubjectRepository{
		db: db,
	}
}

func (r *SubjectRepository) ListActive(
	ctx context.Context,
) ([]tutor.Subject, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	const query = `
		SELECT
			id,
			slug,
			name
		FROM subjects
		WHERE is_active = TRUE
		ORDER BY name, id
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list subjects: %w", err)
	}
	defer rows.Close()

	subjects := make([]tutor.Subject, 0)

	for rows.Next() {
		var subject tutor.Subject

		if err := rows.Scan(
			&subject.ID,
			&subject.Slug,
			&subject.Name,
		); err != nil {
			return nil, fmt.Errorf("scan subject: %w", err)
		}

		subjects = append(subjects, subject)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate subjects: %w", err)
	}

	return subjects, nil
}

func (r *SubjectRepository) ListByTutorID(
	ctx context.Context,
	tutorID uuid.UUID,
) ([]tutor.TutorSubject, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	const query = `
		SELECT
			s.id,
			s.slug,
			s.name,
			ts.price_minor,
			ts.currency,
			ts.default_duration_minutes
		FROM tutor_subjects ts
		JOIN subjects s
			ON s.id = ts.subject_id
		WHERE ts.tutor_id = $1
		  AND s.is_active = TRUE
		ORDER BY s.name, s.id
	`

	rows, err := r.db.Query(ctx, query, tutorID)
	if err != nil {
		return nil, fmt.Errorf("list tutor subjects: %w", err)
	}
	defer rows.Close()

	subjects := make([]tutor.TutorSubject, 0)

	for rows.Next() {
		var subject tutor.TutorSubject

		if err := rows.Scan(
			&subject.SubjectID,
			&subject.Slug,
			&subject.Name,
			&subject.PriceMinor,
			&subject.Currency,
			&subject.DefaultDurationMinutes,
		); err != nil {
			return nil, fmt.Errorf("scan tutor subject: %w", err)
		}

		subjects = append(subjects, subject)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tutor subjects: %w", err)
	}

	return subjects, nil
}

func (r *SubjectRepository) Replace(
	ctx context.Context,
	userID uuid.UUID,
	subjects []tutor.SubjectInput,
) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin subjects transaction: %w", err)
	}

	defer func() {
		rollbackCtx, cancel := context.WithTimeout(
			context.Background(),
			2*time.Second,
		)
		defer cancel()

		_ = tx.Rollback(rollbackCtx)
	}()

	tutorID, err := lockTutorProfile(ctx, tx, userID)
	if err != nil {
		return err
	}

	if len(subjects) > 0 {
		if err := checkActiveSubjects(ctx, tx, subjects); err != nil {
			return err
		}
	}

	const deleteQuery = `
		DELETE FROM tutor_subjects
		WHERE tutor_id = $1
	`

	if _, err := tx.Exec(ctx, deleteQuery, tutorID); err != nil {
		return fmt.Errorf("delete tutor subjects: %w", err)
	}

	if len(subjects) > 0 {
		if err := insertTutorSubjects(ctx, tx, tutorID, subjects); err != nil {
			return err
		}
	}

	if _, err := tx.Exec(ctx, `
		UPDATE tutor_profiles SET version = version + 1 WHERE id = $1`, tutorID); err != nil {
		return fmt.Errorf("update profile version: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit subjects transaction: %w", err)
	}

	return nil
}

func lockTutorProfile(
	ctx context.Context,
	tx pgx.Tx,
	userID uuid.UUID,
) (uuid.UUID, error) {
	const query = `
		SELECT id
		FROM tutor_profiles
		WHERE user_id = $1
		FOR UPDATE
	`

	var tutorID uuid.UUID

	err := tx.QueryRow(ctx, query, userID).Scan(&tutorID)

	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, tutor.ErrProfileNotFound
	}

	if err != nil {
		return uuid.Nil, fmt.Errorf("lock tutor profile: %w", err)
	}

	return tutorID, nil
}

func checkActiveSubjects(
	ctx context.Context,
	tx pgx.Tx,
	subjects []tutor.SubjectInput,
) error {
	ids := make([]uuid.UUID, 0, len(subjects))

	for _, subject := range subjects {
		ids = append(ids, subject.SubjectID)
	}

	const query = `
		SELECT id
		FROM subjects
		WHERE id = ANY($1::uuid[])
		  AND is_active = TRUE
		ORDER BY id
		FOR SHARE
	`

	rows, err := tx.Query(ctx, query, ids)
	if err != nil {
		return fmt.Errorf("check active subjects: %w", err)
	}
	defer rows.Close()

	count := 0

	for rows.Next() {
		var id uuid.UUID

		if err := rows.Scan(&id); err != nil {
			return fmt.Errorf("scan active subject: %w", err)
		}

		count++
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate active subjects: %w", err)
	}

	if count != len(ids) {
		return tutor.ErrSubjectUnavailable
	}

	return nil
}

func insertTutorSubjects(
	ctx context.Context,
	tx pgx.Tx,
	tutorID uuid.UUID,
	subjects []tutor.SubjectInput,
) error {
	const query = `
		INSERT INTO tutor_subjects (
			tutor_id,
			subject_id,
			price_minor,
			currency,
			default_duration_minutes
		)
		VALUES ($1, $2, $3, $4, $5)
	`

	batch := &pgx.Batch{}

	for _, subject := range subjects {
		batch.Queue(
			query,
			tutorID,
			subject.SubjectID,
			subject.PriceMinor,
			subject.Currency,
			subject.DefaultDurationMinutes,
		)
	}

	results := tx.SendBatch(ctx, batch)

	if err := results.Close(); err != nil {
		return fmt.Errorf("insert tutor subjects: %w", err)
	}

	return nil
}
