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

func (r *UserRepository) CreateWithSession(
	ctx context.Context,
	u user.User,
	passwordHash string,
	session user.RefreshSession,
) (*user.User, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin registration: %w", err)
	}
	defer tx.Rollback(ctx)

	const query = `
		INSERT INTO users (
			id,
			email,
			password_hash,
			role,
			display_name
		)
		VALUES ($1, $2, $3, $4, $5)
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

	created, err := scanUser(tx.QueryRow(
		ctx,
		query,
		u.ID,
		u.Email,
		passwordHash,
		u.Role,
		u.DisplayName,
	))

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) &&
			pgErr.Code == "23505" &&
			pgErr.ConstraintName == "users_email_unique" {
			return nil, user.ErrEmailAlreadyExists
		}

		return nil, fmt.Errorf("insert user: %w", err)
	}

	session.UserID = created.ID

	if err := insertSession(ctx, tx, session); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit registration: %w", err)
	}

	return created, nil
}
