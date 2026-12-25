package user

import (
	"context"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

func (uc *UseCase) newSession(
	userID uuid.UUID,
) (RefreshSession, string, error) {
	raw, hash, err := uc.tokens.GenerateRefreshToken()
	if err != nil {
		return RefreshSession{}, "", err
	}

	session := RefreshSession{
		ID:        uuid.New(),
		UserID:    userID,
		FamilyID:  uuid.New(),
		TokenHash: hash,
		ExpiresAt: time.Now().UTC().Add(uc.refreshTTL),
	}

	return session, raw, nil
}

func (uc *UseCase) startSession(
	ctx context.Context,
	credentials *Credentials,
) (*Tokens, error) {
	session, raw, err := uc.newSession(credentials.User.ID)
	if err != nil {
		return nil, err
	}

	tokens, err := uc.issueAccessToken(
		credentials.User,
		session.FamilyID,
	)
	if err != nil {
		return nil, err
	}

	err = uc.sessions.Create(
		ctx,
		session,
		credentials.PasswordHash,
	)
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}

	tokens.RefreshToken = raw

	return tokens, nil
}

func (uc *UseCase) Refresh(
	ctx context.Context,
	raw string,
) (*Tokens, error) {
	if len(raw) != 43 {
		return nil, ErrInvalidRefreshToken
	}

	oldHash := uc.tokens.HashRefreshToken(raw)

	next, newRaw, err := uc.newSession(uuid.Nil)
	if err != nil {
		return nil, err
	}

	u, familyID, err := uc.sessions.Rotate(ctx, oldHash, next)
	if err != nil {
		return nil, fmt.Errorf("rotate refresh token: %w", err)
	}

	tokens, err := uc.issueAccessToken(*u, familyID)
	if err != nil {
		return nil, err
	}

	tokens.RefreshToken = newRaw

	return tokens, nil
}

func (uc *UseCase) Logout(
	ctx context.Context,
	userID uuid.UUID,
	familyID uuid.UUID,
) error {
	return uc.sessions.RevokeFamily(ctx, userID, familyID)
}

func (uc *UseCase) LogoutAll(
	ctx context.Context,
	userID uuid.UUID,
) error {
	return uc.sessions.RevokeAll(ctx, userID)
}

func (uc *UseCase) ChangePassword(
	ctx context.Context,
	userID uuid.UUID,
	input ChangePasswordInput,
) error {
	length := utf8.RuneCountInString(input.NewPassword)

	if length < 12 || length > 128 {
		return ErrInvalidPassword
	}

	u, err := uc.GetProfile(ctx, userID)
	if err != nil {
		return err
	}

	credentials, err := uc.repo.FindByEmail(ctx, u.Email)
	if err != nil {
		return fmt.Errorf("find credentials: %w", err)
	}

	err = uc.verifyPassword(
		ctx,
		input.CurrentPassword,
		credentials.PasswordHash,
	)
	if err != nil {
		return err
	}

	if input.CurrentPassword == input.NewPassword {
		return ErrPasswordUnchanged
	}

	newHash, err := uc.hashPassword(ctx, input.NewPassword)
	if err != nil {
		return err
	}

	return uc.sessions.ChangePassword(
		ctx,
		userID,
		credentials.PasswordHash,
		newHash,
	)
}
