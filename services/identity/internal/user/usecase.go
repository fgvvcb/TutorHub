package user

import (
	"context"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

type Repository interface {
	Create(
		ctx context.Context,
		u User,
		passwordHash string,
	) (*User, error)

	FindByEmail(
		ctx context.Context,
		email string,
	) (*Credentials, error)

	FindByID(
		ctx context.Context,
		id uuid.UUID,
	) (*User, error)

	UpdateProfile(
		ctx context.Context,
		id uuid.UUID,
		input UpdateProfileInput,
	) (*User, error)
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(password, encoded string) bool
}

type TokenManager interface {
	GenerateAccessToken(
		userID uuid.UUID,
		role Role,
		sessionID uuid.UUID,
	) (string, error)

	AccessTTL() time.Duration
}

type UseCase struct {
	repo      Repository
	hasher    PasswordHasher
	tokens    TokenManager
	hashSlots chan struct{}
}

func NewUseCase(
	repo Repository,
	hasher PasswordHasher,
	tokens TokenManager,
) *UseCase {
	return &UseCase{
		repo:      repo,
		hasher:    hasher,
		tokens:    tokens,
		hashSlots: make(chan struct{}, 2),
	}
}

func (uc *UseCase) Register(
	ctx context.Context,
	input RegisterInput,
) (*User, error) {
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	input.DisplayName = strings.TrimSpace(input.DisplayName)

	if err := validateRegistration(input); err != nil {
		return nil, err
	}

	select {
	case uc.hashSlots <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		return nil, ErrUnavailable
	}

	passwordHash, err := uc.hasher.Hash(input.Password)

	<-uc.hashSlots

	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	u := User{
		Email:       input.Email,
		Role:        input.Role,
		DisplayName: input.DisplayName,
	}

	createdUser, err := uc.repo.Create(ctx, u, passwordHash)
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	return createdUser, nil
}

func validateRegistration(input RegisterInput) error {
	address, err := mail.ParseAddress(input.Email)

	if err != nil ||
		address.Address != input.Email ||
		len(input.Email) > 254 {
		return ErrInvalidEmail
	}

	passwordLength := utf8.RuneCountInString(input.Password)

	if passwordLength < 12 || passwordLength > 128 {
		return ErrInvalidPassword
	}

	if input.Role != RoleStudent && input.Role != RoleTutor {
		return ErrInvalidRole
	}

	if input.DisplayName == "" ||
		utf8.RuneCountInString(input.DisplayName) > 120 ||
		strings.ContainsRune(input.DisplayName, 0) {
		return ErrInvalidDisplayName
	}

	return nil
}
