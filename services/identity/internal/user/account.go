package user

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

func (uc *UseCase) Login(
	ctx context.Context,
	input LoginInput,
) (*Tokens, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))

	if email == "" || input.Password == "" {
		return nil, ErrInvalidCredentials
	}

	credentials, err := uc.repo.FindByEmail(ctx, email)
	if errors.Is(err, ErrUserNotFound) {
		return nil, ErrInvalidCredentials
	}

	if err != nil {
		return nil, fmt.Errorf("find credentials: %w", err)
	}

	select {
	case uc.hashSlots <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		return nil, ErrUnavailable
	}

	valid := uc.hasher.Verify(
		input.Password,
		credentials.PasswordHash,
	)

	<-uc.hashSlots

	if !valid {
		return nil, ErrInvalidCredentials
	}

	if credentials.User.Status == StatusBlocked {
		return nil, ErrAccountBlocked
	}

	return uc.issueAccessToken(
		credentials.User,
		uuid.New(),
	)
}

func (uc *UseCase) issueAccessToken(
	u User,
	sessionID uuid.UUID,
) (*Tokens, error) {
	token, err := uc.tokens.GenerateAccessToken(
		u.ID,
		u.Role,
		sessionID,
	)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}

	return &Tokens{
		AccessToken:     token,
		AccessExpiresIn: int64(uc.tokens.AccessTTL().Seconds()),
	}, nil
}

func (uc *UseCase) GetProfile(
	ctx context.Context,
	id uuid.UUID,
) (*User, error) {
	u, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get profile: %w", err)
	}

	if u.Status == StatusBlocked {
		return nil, ErrAccountBlocked
	}

	return u, nil
}

func (uc *UseCase) UpdateProfile(
	ctx context.Context,
	id uuid.UUID,
	input UpdateProfileInput,
) (*User, error) {
	if input.DisplayName == nil &&
		input.Timezone == nil &&
		input.Locale == nil {
		return nil, ErrEmptyUpdate
	}

	if input.DisplayName != nil {
		name := strings.TrimSpace(*input.DisplayName)

		if name == "" ||
			utf8.RuneCountInString(name) > 120 ||
			strings.ContainsRune(name, 0) {
			return nil, ErrInvalidDisplayName
		}

		input.DisplayName = &name
	}

	if input.Timezone != nil {
		if *input.Timezone == "" ||
			*input.Timezone == "Local" ||
			len(*input.Timezone) > 64 {
			return nil, ErrInvalidTimezone
		}

		if _, err := time.LoadLocation(*input.Timezone); err != nil {
			return nil, ErrInvalidTimezone
		}
	}

	if input.Locale != nil {
		locale := strings.TrimSpace(*input.Locale)

		if locale == "" ||
			len(locale) > 16 ||
			strings.ContainsRune(locale, 0) {
			return nil, ErrInvalidLocale
		}

		input.Locale = &locale
	}

	return uc.repo.UpdateProfile(ctx, id, input)
}
