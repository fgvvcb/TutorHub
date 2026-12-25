package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"tutorhub/identity/internal/user"
)

type SessionRepository struct {
	db *pgxpool.Pool
}

func NewSessionRepository(db *pgxpool.Pool) *SessionRepository {
	return &SessionRepository{
		db: db,
	}
}

func insertSession(
	ctx context.Context,
	tx pgx.Tx,
	s user.RefreshSession,
) error {
	const query = `
		INSERT INTO refresh_sessions (
			id,
			user_id,
			family_id,
			token_hash,
			expires_at
		)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := tx.Exec(
		ctx,
		query,
		s.ID,
		s.UserID,
		s.FamilyID,
		s.TokenHash,
		s.ExpiresAt,
	)

	if err != nil {
		return fmt.Errorf("insert refresh session: %w", err)
	}

	return nil
}

func (r *SessionRepository) Create(
	ctx context.Context,
	session user.RefreshSession,
	expectedPasswordHash string,
) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin session transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var status user.Status
	var passwordHash string

	err = tx.QueryRow(ctx, `
		SELECT status, password_hash
		FROM users
		WHERE id = $1
		FOR UPDATE
	`, session.UserID).Scan(
		&status,
		&passwordHash,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return user.ErrInvalidCredentials
	}

	if err != nil {
		return fmt.Errorf("lock user: %w", err)
	}

	if status != user.StatusActive {
		return user.ErrAccountBlocked
	}

	if passwordHash != expectedPasswordHash {
		return user.ErrInvalidCredentials
	}

	if err := insertSession(ctx, tx, session); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *SessionRepository) Rotate(
	ctx context.Context,
	oldHash []byte,
	next user.RefreshSession,
) (*user.User, uuid.UUID, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, uuid.Nil, fmt.Errorf("begin rotation: %w", err)
	}
	defer tx.Rollback(ctx)

	var userID uuid.UUID

	err = tx.QueryRow(ctx, `
		SELECT user_id
		FROM refresh_sessions
		WHERE token_hash = $1
	`, oldHash).Scan(&userID)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, uuid.Nil, user.ErrInvalidRefreshToken
	}

	if err != nil {
		return nil, uuid.Nil, fmt.Errorf("find session: %w", err)
	}

	u, err := scanUser(tx.QueryRow(ctx, `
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
		FOR UPDATE
	`, userID))

	if err != nil {
		return nil, uuid.Nil, err
	}

	if u.Status != user.StatusActive {
		return nil, uuid.Nil, user.ErrAccountBlocked
	}

	var sessionID uuid.UUID
	var familyID uuid.UUID
	var used bool
	var revoked bool
	var expired bool

	err = tx.QueryRow(ctx, `
		SELECT
			id,
			family_id,
			used_at IS NOT NULL,
			revoked_at IS NOT NULL,
			expires_at <= clock_timestamp()
		FROM refresh_sessions
		WHERE token_hash = $1
		  AND user_id = $2
		FOR UPDATE
	`, oldHash, userID).Scan(
		&sessionID,
		&familyID,
		&used,
		&revoked,
		&expired,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, uuid.Nil, user.ErrInvalidRefreshToken
	}

	if err != nil {
		return nil, uuid.Nil, fmt.Errorf("lock session: %w", err)
	}

	if used {
		_, err = tx.Exec(ctx, `
			UPDATE refresh_sessions
			SET revoked_at = NOW()
			WHERE family_id = $1
			  AND user_id = $2
			  AND revoked_at IS NULL
		`, familyID, userID)

		if err != nil {
			return nil, uuid.Nil, fmt.Errorf("revoke family: %w", err)
		}

		if err := tx.Commit(ctx); err != nil {
			return nil, uuid.Nil, fmt.Errorf("commit revocation: %w", err)
		}

		return nil, uuid.Nil, user.ErrRefreshTokenReused
	}

	if revoked || expired {
		return nil, uuid.Nil, user.ErrInvalidRefreshToken
	}

	next.UserID = userID
	next.FamilyID = familyID

	if err := insertSession(ctx, tx, next); err != nil {
		return nil, uuid.Nil, err
	}

	_, err = tx.Exec(ctx, `
		UPDATE refresh_sessions
		SET used_at = NOW(),
		    replaced_by = $2
		WHERE id = $1
	`, sessionID, next.ID)

	if err != nil {
		return nil, uuid.Nil, fmt.Errorf("mark session used: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, uuid.Nil, fmt.Errorf("commit rotation: %w", err)
	}

	return u, familyID, nil
}

func (r *SessionRepository) RevokeFamily(
	ctx context.Context,
	userID uuid.UUID,
	familyID uuid.UUID,
) error {
	return r.revoke(ctx, userID, &familyID)
}

func (r *SessionRepository) RevokeAll(
	ctx context.Context,
	userID uuid.UUID,
) error {
	return r.revoke(ctx, userID, nil)
}

func (r *SessionRepository) revoke(
	ctx context.Context,
	userID uuid.UUID,
	familyID *uuid.UUID,
) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin revocation: %w", err)
	}
	defer tx.Rollback(ctx)

	var id uuid.UUID

	err = tx.QueryRow(ctx, `
		SELECT id
		FROM users
		WHERE id = $1
		FOR UPDATE
	`, userID).Scan(&id)

	if err != nil {
		return fmt.Errorf("lock user: %w", err)
	}

	_, err = tx.Exec(ctx, `
		UPDATE refresh_sessions
		SET revoked_at = NOW()
		WHERE user_id = $1
		  AND ($2::uuid IS NULL OR family_id = $2)
		  AND revoked_at IS NULL
	`, userID, familyID)

	if err != nil {
		return fmt.Errorf("revoke sessions: %w", err)
	}

	return tx.Commit(ctx)
}

func (r *SessionRepository) ChangePassword(
	ctx context.Context,
	userID uuid.UUID,
	oldHash string,
	newHash string,
) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin password change: %w", err)
	}
	defer tx.Rollback(ctx)

	result, err := tx.Exec(ctx, `
		UPDATE users
		SET password_hash = $2,
		    updated_at = NOW()
		WHERE id = $1
		  AND password_hash = $3
		  AND status = 'ACTIVE'
	`, userID, newHash, oldHash)

	if err != nil {
		return fmt.Errorf("update password: %w", err)
	}

	if result.RowsAffected() == 0 {
		return user.ErrInvalidCredentials
	}

	_, err = tx.Exec(ctx, `
		UPDATE refresh_sessions
		SET revoked_at = NOW()
		WHERE user_id = $1
		  AND revoked_at IS NULL
	`, userID)

	if err != nil {
		return fmt.Errorf("revoke sessions: %w", err)
	}

	return tx.Commit(ctx)
}
