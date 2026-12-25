package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"tutorhub/identity/internal/user"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) Create(
	ctx context.Context,
	u user.User,
	passwordHash string,
) (*user.User, error) {
	const query = `
		INSERT INTO users (
			email,
			password_hash,
			role,
			display_name
		)
		VALUES ($1, $2, $3, $4)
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

	var created user.User

	err := r.db.QueryRow(
		ctx,
		query,
		u.Email,
		passwordHash,
		u.Role,
		u.DisplayName,
	).Scan(
		&created.ID,
		&created.Email,
		&created.Role,
		&created.Status,
		&created.DisplayName,
		&created.Timezone,
		&created.Locale,
		&created.CreatedAt,
		&created.UpdatedAt,
	)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" &&
				pgErr.ConstraintName == "users_email_unique" {
				return nil, user.ErrEmailAlreadyExists
			}

			return nil, fmt.Errorf("insert user: %w", err)
		}

		if errors.Is(err, context.DeadlineExceeded) ||
			pgconn.SafeToRetry(err) {
			return nil, user.ErrUnavailable
		}

		return nil, fmt.Errorf("insert user: %w", err)
	}

	return &created, nil
}
