package booking

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"tutorhub/booking/internal/availability"
)

type Repository interface {
	FindResult(
		ctx context.Context,
		userID uuid.UUID,
		key string,
		hash []byte,
	) (*CreateResult, error)

	Create(
		ctx context.Context,
		command CreateCommand,
	) (*CreateResult, error)
}

type TutorClient interface {
	GetOffer(
		ctx context.Context,
		tutorID uuid.UUID,
		subjectID uuid.UUID,
	) (*Offer, error)
}

type RateLimiter interface {
	AllowBooking(
		ctx context.Context,
		userID uuid.UUID,
		limit int,
	) (bool, error)
}

type Policy struct {
	PendingTTL time.Duration
	MinLead    time.Duration
	RateLimit  int
}

type UseCase struct {
	repo    Repository
	tutors  TutorClient
	limiter RateLimiter
	policy  Policy
	now     func() time.Time
}

func NewUseCase(
	repo Repository,
	tutors TutorClient,
	limiter RateLimiter,
	policy Policy,
) *UseCase {
	return &UseCase{
		repo:    repo,
		tutors:  tutors,
		limiter: limiter,
		policy:  policy,
		now:     time.Now,
	}
}

func (uc *UseCase) Create(
	ctx context.Context,
	input CreateInput,
) (*CreateResult, error) {
	input.IdempotencyKey = strings.TrimSpace(input.IdempotencyKey)

	if !validIdempotencyKey(input.IdempotencyKey) {
		return nil, ErrInvalidIdempotencyKey
	}

	if input.StudentID == uuid.Nil {
		return nil, ErrInvalidBooking
	}

	input.StartsAt = input.StartsAt.UTC()

	hash, err := requestHash(input)
	if err != nil {
		return nil, err
	}

	existing, err := uc.repo.FindResult(
		ctx,
		input.StudentID,
		input.IdempotencyKey,
		hash,
	)
	if err != nil {
		return nil, err
	}

	if existing != nil {
		return existing, nil
	}

	if err := validateInput(input); err != nil {
		return nil, err
	}

	if !input.StartsAt.After(uc.now().Add(uc.policy.MinLead)) {
		return nil, ErrStartTooSoon
	}

	allowed, err := uc.limiter.AllowBooking(
		ctx,
		input.StudentID,
		uc.policy.RateLimit,
	)
	if err != nil {
		return nil, err
	}

	if !allowed {
		return nil, ErrRateLimit
	}

	offer, err := uc.tutors.GetOffer(
		ctx,
		input.TutorID,
		input.SubjectID,
	)
	if err != nil {
		return nil, err
	}

	if offer.DurationMinutes != input.DurationMinutes {
		return nil, ErrInvalidDuration
	}

	duration := time.Duration(input.DurationMinutes) * time.Minute

	b := Booking{
		ID:        uuid.New(),
		StudentID: input.StudentID,
		TutorID:   input.TutorID,
		SubjectID: input.SubjectID,

		Status: StatusPending,

		StartsAt: input.StartsAt,
		EndsAt:   input.StartsAt.Add(duration),

		PriceMinor: offer.PriceMinor,
		Currency:   offer.Currency,

		SubjectName: offer.SubjectName,
		TutorName:   offer.TutorName,
	}

	return uc.repo.Create(ctx, CreateCommand{
		Booking:        b,
		IdempotencyKey: input.IdempotencyKey,
		RequestHash:    hash,
		CorrelationID:  input.CorrelationID,
		MinLead:        uc.policy.MinLead,
		PendingTTL:     uc.policy.PendingTTL,
	})
}

func validateInput(input CreateInput) error {
	if input.TutorID == uuid.Nil ||
		input.SubjectID == uuid.Nil ||
		input.StartsAt.IsZero() {
		return ErrInvalidBooking
	}

	if input.DurationMinutes < availability.MinDurationMinutes ||
		input.DurationMinutes > availability.MaxDurationMinutes {
		return ErrInvalidDuration
	}

	if !input.StartsAt.Equal(
		input.StartsAt.Truncate(availability.SlotStep),
	) {
		return ErrInvalidStartTime
	}

	return nil
}

func validIdempotencyKey(key string) bool {
	if len(key) == 0 || len(key) > 128 {
		return false
	}

	for _, character := range key {
		if character < 33 || character > 126 {
			return false
		}
	}

	return true
}

func requestHash(input CreateInput) ([]byte, error) {
	payload := struct {
		TutorID         uuid.UUID
		SubjectID       uuid.UUID
		StartsAt        time.Time
		DurationMinutes int
	}{
		TutorID:         input.TutorID,
		SubjectID:       input.SubjectID,
		StartsAt:        input.StartsAt,
		DurationMinutes: input.DurationMinutes,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal booking input: %w", err)
	}

	hash := sha256.Sum256(data)

	return hash[:], nil
}

func PendingExpiration(
	now time.Time,
	start time.Time,
	pendingTTL time.Duration,
	minLead time.Duration,
) (time.Time, error) {
	expiration := now.Add(pendingTTL)

	deadline := start.Add(-minLead)

	if deadline.Before(expiration) {
		expiration = deadline
	}

	if !expiration.After(now) {
		return time.Time{}, ErrStartTooSoon
	}

	return expiration.UTC(), nil
}
