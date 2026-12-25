package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"tutorhub/identity/internal/user"
)

func (r *UserRepository) FindByEmail(
	ctx context.Context,
	email string,
) (*user.Credentials, error) {
	const query = `
		SELECT
			id,
			email,
			password_hash,
			role,
			status,
			display_name,
			timezone,
			locale,
			created_at,
			updated_at
		FROM users
		WHERE LOWER(email) = LOWER($1)
	`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var c user.Credentials

	err := r.db.QueryRow(ctx, query, email).Scan(
		&c.User.ID,
		&c.User.Email,
		&c.PasswordHash,
		&c.User.Role,
		&c.User.Status,
		&c.User.DisplayName,
		&c.User.Timezone,
		&c.User.Locale,
		&c.User.CreatedAt,
		&c.User.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, user.ErrUserNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("find user by email: %w", err)
	}

	return &c, nil
}

func (r *UserRepository) FindByID(
	ctx context.Context,
	id uuid.UUID,
) (*user.User, error) {
	const query = `
		SELECT
			id,
			email,
			role,
			status,
			display_name,
			timezone,
			locale,
			created_at,
			updated_at
		FROM users
		WHERE id = $1
	`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	return scanUser(r.db.QueryRow(ctx, query, id))
}

func (r *UserRepository) UpdateProfile(
	ctx context.Context,
	id uuid.UUID,
	input user.UpdateProfileInput,
) (*user.User, error) {
	const query = `
		UPDATE users
		SET
			display_name = COALESCE($2, display_name),
			timezone = COALESCE($3, timezone),
			locale = COALESCE($4, locale),
			updated_at = NOW()
		WHERE id = $1 AND status = 'ACTIVE'
		RETURNING
			id,
			email,
			role,
			status,
			display_name,
			timezone,
			locale,
			created_at,
			updated_at
	`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	return scanUser(r.db.QueryRow(
		ctx,
		query,
		id,
		input.DisplayName,
		input.Timezone,
		input.Locale,
	))
}

func scanUser(row pgx.Row) (*user.User, error) {
	var u user.User

	err := row.Scan(
		&u.ID,
		&u.Email,
		&u.Role,
		&u.Status,
		&u.DisplayName,
		&u.Timezone,
		&u.Locale,
		&u.CreatedAt,
		&u.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, user.ErrUserNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("scan user: %w", err)
	}

	return &u, nil
}
