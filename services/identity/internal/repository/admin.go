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

func (r *UserRepository) UpdateStatus(
	ctx context.Context,
	id uuid.UUID,
	status user.Status,
) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin status update: %w", err)
	}
	defer tx.Rollback(ctx)

	var role user.Role

	err = tx.QueryRow(ctx, `
		SELECT role
		FROM users
		WHERE id = $1
		FOR UPDATE
	`, id).Scan(&role)

	if errors.Is(err, pgx.ErrNoRows) {
		return user.ErrUserNotFound
	}

	if err != nil {
		return fmt.Errorf("lock user: %w", err)
	}

	if role == user.RoleAdmin {
		return user.ErrForbidden
	}

	_, err = tx.Exec(ctx, `
		UPDATE users
		SET status = $2,
		    updated_at = NOW()
		WHERE id = $1
	`, id, status)

	if err != nil {
		return fmt.Errorf("update user status: %w", err)
	}

	if status == user.StatusBlocked {
		_, err = tx.Exec(ctx, `
			UPDATE refresh_sessions
			SET revoked_at = NOW()
			WHERE user_id = $1
			  AND revoked_at IS NULL
		`, id)

		if err != nil {
			return fmt.Errorf("revoke sessions: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit status update: %w", err)
	}

	return nil
}
