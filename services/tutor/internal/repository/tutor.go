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

	"tutorhub/tutor/internal/tutor"
)

const queryTimeout = 3 * time.Second

const profileColumns = `
	id,
	user_id,
	display_name,
	headline,
	bio,
	experience_years,
	timezone,
	city,
	online_enabled,
	offline_enabled,
	status,
	rating,
	reviews_count,
	version,
	created_at,
	updated_at
`

type TutorRepository struct {
	db *pgxpool.Pool
}

func NewTutorRepository(db *pgxpool.Pool) *TutorRepository {
	return &TutorRepository{
		db: db,
	}
}

func (r *TutorRepository) Create(
	ctx context.Context,
	profile tutor.Profile,
) (*tutor.Profile, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	const query = `
		INSERT INTO tutor_profiles (
			user_id,
			display_name,
			headline,
			bio,
			experience_years,
			timezone,
			city,
			online_enabled,
			offline_enabled,
			status
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING ` + profileColumns

	row := r.db.QueryRow(
		ctx,
		query,
		profile.UserID,
		profile.DisplayName,
		profile.Headline,
		profile.Bio,
		profile.ExperienceYears,
		profile.Timezone,
		profile.City,
		profile.OnlineEnabled,
		profile.OfflineEnabled,
		profile.Status,
	)

	result, err := scanProfile(row)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) &&
			pgErr.Code == "23505" &&
			pgErr.ConstraintName == "tutor_profiles_user_id_key" {
			return nil, tutor.ErrProfileExists
		}

		return nil, fmt.Errorf("create tutor profile: %w", err)
	}

	return result, nil
}

func (r *TutorRepository) FindByID(
	ctx context.Context,
	id uuid.UUID,
) (*tutor.Profile, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	const query = `
		SELECT ` + profileColumns + `
		FROM tutor_profiles
		WHERE id = $1
	`

	row := r.db.QueryRow(ctx, query, id)

	return scanProfile(row)
}

func (r *TutorRepository) FindByUserID(
	ctx context.Context,
	userID uuid.UUID,
) (*tutor.Profile, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	const query = `
		SELECT ` + profileColumns + `
		FROM tutor_profiles
		WHERE user_id = $1
	`

	row := r.db.QueryRow(ctx, query, userID)

	return scanProfile(row)
}

func (r *TutorRepository) Update(
	ctx context.Context,
	profile tutor.Profile,
) (*tutor.Profile, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	const query = `
		UPDATE tutor_profiles
		SET
			display_name = $2,
			headline = $3,
			bio = $4,
			experience_years = $5,
			timezone = $6,
			city = $7,
			online_enabled = $8,
			offline_enabled = $9,
			version = version + 1,
			updated_at = NOW()
		WHERE user_id = $1
		  AND version = $10
		RETURNING ` + profileColumns

	row := r.db.QueryRow(
		ctx,
		query,
		profile.UserID,
		profile.DisplayName,
		profile.Headline,
		profile.Bio,
		profile.ExperienceYears,
		profile.Timezone,
		profile.City,
		profile.OnlineEnabled,
		profile.OfflineEnabled,
		profile.Version,
	)

	result, err := scanProfile(row)

	if errors.Is(err, tutor.ErrProfileNotFound) {
		return nil, tutor.ErrConflict
	}

	if err != nil {
		return nil, fmt.Errorf("update tutor profile: %w", err)
	}

	return result, nil
}

func (r *TutorRepository) UpdateStatus(
	ctx context.Context,
	id uuid.UUID,
	status tutor.Status,
) error {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	const query = `
		UPDATE tutor_profiles
		SET
			status = $2,
			version = version + 1,
			updated_at = NOW()
		WHERE id = $1
	`

	result, err := r.db.Exec(ctx, query, id, status)
	if err != nil {
		return fmt.Errorf("update tutor status: %w", err)
	}

	if result.RowsAffected() == 0 {
		return tutor.ErrProfileNotFound
	}

	return nil
}

func scanProfile(row pgx.Row) (*tutor.Profile, error) {
	var profile tutor.Profile

	err := row.Scan(
		&profile.ID,
		&profile.UserID,
		&profile.DisplayName,
		&profile.Headline,
		&profile.Bio,
		&profile.ExperienceYears,
		&profile.Timezone,
		&profile.City,
		&profile.OnlineEnabled,
		&profile.OfflineEnabled,
		&profile.Status,
		&profile.Rating,
		&profile.ReviewsCount,
		&profile.Version,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, tutor.ErrProfileNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("scan tutor profile: %w", err)
	}

	return &profile, nil
}
