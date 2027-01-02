package booking

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

var (
	ErrBookingNotFound = errors.New("booking not found")
	ErrForbidden       = errors.New("access denied")
	ErrTransition      = errors.New("invalid booking transition")
	ErrReason          = errors.New("invalid reason")
)

// TutorID is a profile ID resolved by Tutor. UserID always comes from the JWT.
type Participant struct {
	UserID  uuid.UUID
	TutorID uuid.UUID
}

type Change struct {
	ID            uuid.UUID
	Actor         Participant
	Target        Status
	Reason        string
	CorrelationID string
}

type Details struct {
	CreatedSnapshot
	TutorName          string     `json:"tutor_name"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
	CancelledBy        *uuid.UUID `json:"cancelled_by,omitempty"`
	CancellationReason *string    `json:"cancellation_reason,omitempty"`
}

type lifecycleStore interface {
	FindBooking(context.Context, Participant, uuid.UUID) (Details, error)
	ListBookings(context.Context, Participant, int, int) ([]Details, error)
	ChangeStatus(context.Context, Change) (Details, error)
}

type LifecycleUseCase struct {
	store lifecycleStore
}

func NewLifecycleUseCase(store lifecycleStore) *LifecycleUseCase {
	return &LifecycleUseCase{store: store}
}

func (u *LifecycleUseCase) Get(ctx context.Context, p Participant, id uuid.UUID) (Details, error) {
	if p.UserID == uuid.Nil || id == uuid.Nil {
		return Details{}, ErrInvalidBooking
	}
	return u.store.FindBooking(ctx, p, id)
}

func (u *LifecycleUseCase) List(ctx context.Context, p Participant, limit, offset int) ([]Details, error) {
	if p.UserID == uuid.Nil || limit < 1 || limit > 100 || offset < 0 {
		return nil, ErrInvalidBooking
	}
	return u.store.ListBookings(ctx, p, limit, offset)
}

func (u *LifecycleUseCase) Apply(ctx context.Context, c Change) (Details, error) {
	if c.Actor.UserID == uuid.Nil || c.ID == uuid.Nil {
		return Details{}, ErrInvalidBooking
	}
	c.Reason = strings.TrimSpace(c.Reason)
	if utf8.RuneCountInString(c.Reason) > 500 || strings.ContainsRune(c.Reason, 0) {
		return Details{}, ErrReason
	}
	switch c.Target {
	case StatusConfirmed, StatusRejected:
		if c.Actor.TutorID == uuid.Nil {
			return Details{}, ErrForbidden
		}
		if c.Target == StatusConfirmed && c.Reason != "" {
			return Details{}, ErrReason
		}
	case StatusCancelled:
		// Both participants can cancel before the lesson starts.
	default:
		return Details{}, ErrTransition
	}
	return u.store.ChangeStatus(ctx, c)
}

// CheckTransition runs after the row lock has been acquired, using the database clock.
func (b Details) CheckTransition(target Status, now time.Time) error {
	switch b.Status {
	case StatusPending:
		if !now.Before(b.PendingExpiresAt) {
			if target == StatusExpired {
				return nil
			}
			return ErrTransition
		}
		if now.Before(b.StartsAt) {
			switch target {
			case StatusConfirmed, StatusRejected, StatusCancelled:
				return nil
			}
		}
	case StatusConfirmed:
		if target == StatusCancelled && now.Before(b.StartsAt) {
			return nil
		}
		if target == StatusCompleted && !now.Before(b.EndsAt) {
			return nil
		}
	}
	return ErrTransition
}
