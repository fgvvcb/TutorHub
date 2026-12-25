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
	CreateWithSession(
		ctx context.Context,
		u User,
		passwordHash string,
		session RefreshSession,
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

type SessionRepository interface {
	Create(
		ctx context.Context,
		session RefreshSession,
		expectedPasswordHash string,
	) error

	Rotate(
		ctx context.Context,
		oldHash []byte,
		next RefreshSession,
	) (*User, uuid.UUID, error)

	RevokeFamily(
		ctx context.Context,
		userID uuid.UUID,
		familyID uuid.UUID,
	) error

	RevokeAll(
		ctx context.Context,
		userID uuid.UUID,
	) error

	ChangePassword(
		ctx context.Context,
		userID uuid.UUID,
		oldHash string,
		newHash string,
	) error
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

	GenerateRefreshToken() (string, []byte, error)

	HashRefreshToken(token string) []byte

	AccessTTL() time.Duration
}

type UseCase struct {
	repo       Repository
	sessions   SessionRepository
	hasher     PasswordHasher
	tokens     TokenManager
	refreshTTL time.Duration
	hashSlots  chan struct{}
}

func NewUseCase(
	repo Repository,
	sessions SessionRepository,
	hasher PasswordHasher,
	tokens TokenManager,
	refreshTTL time.Duration,
) *UseCase {
	return &UseCase{
		repo:       repo,
		sessions:   sessions,
		hasher:     hasher,
		tokens:     tokens,
		refreshTTL: refreshTTL,
		hashSlots:  make(chan struct{}, 2),
	}
}

func (uc *UseCase) Register(
	ctx context.Context,
	input RegisterInput,
) (*Tokens, error) {
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	input.DisplayName = strings.TrimSpace(input.DisplayName)

	if err := validateRegistration(input); err != nil {
		return nil, err
	}

	passwordHash, err := uc.hashPassword(ctx, input.Password)
	if err != nil {
		return nil, err
	}

	u := User{
		ID:          uuid.New(),
		Email:       input.Email,
		Role:        input.Role,
		DisplayName: input.DisplayName,
	}

	session, raw, err := uc.newSession(u.ID)
	if err != nil {
		return nil, err
	}

	tokens, err := uc.issueAccessToken(u, session.FamilyID)
	if err != nil {
		return nil, err
	}

	_, err = uc.repo.CreateWithSession(
		ctx,
		u,
		passwordHash,
		session,
	)
	if err != nil {
		return nil, fmt.Errorf("register user: %w", err)
	}

	tokens.RefreshToken = raw

	return tokens, nil
}

func (uc *UseCase) hashPassword(
	ctx context.Context,
	password string,
) (string, error) {
	select {
	case uc.hashSlots <- struct{}{}:
	case <-ctx.Done():
		return "", ctx.Err()
	default:
		return "", ErrUnavailable
	}

	defer func() {
		<-uc.hashSlots
	}()

	return uc.hasher.Hash(password)
}

func (uc *UseCase) verifyPassword(
	ctx context.Context,
	password string,
	hash string,
) error {
	select {
	case uc.hashSlots <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	default:
		return ErrUnavailable
	}

	defer func() {
		<-uc.hashSlots
	}()

	if !uc.hasher.Verify(password, hash) {
		return ErrInvalidCredentials
	}

	return nil
}

func validateRegistration(input RegisterInput) error {
	address, err := mail.ParseAddress(input.Email)

	if err != nil ||
		address.Address != input.Email ||
		len(input.Email) > 254 {
		return ErrInvalidEmail
	}

	length := utf8.RuneCountInString(input.Password)

	if length < 12 || length > 128 {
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
