package availability

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

const (
	DefaultDurationMinutes = 60

	MinDurationMinutes = 15
	MaxDurationMinutes = 240

	SlotStep = 15 * time.Minute

	MaxSearchRange = 31 * 24 * time.Hour
)

var (
	ErrInvalidSearchRange = errors.New("invalid slot search range")

	ErrSearchRangeTooLarge = errors.New("slot search range is too large")

	ErrInvalidDuration = errors.New("invalid lesson duration")
)

type SlotInput struct {
	TutorID         uuid.UUID
	From            time.Time
	To              time.Time
	DurationMinutes int
}

type Slot struct {
	StartsAt time.Time
	EndsAt   time.Time
}

type SlotResult struct {
	TutorID         uuid.UUID
	DurationMinutes int
	Items           []Slot
}

type Interval struct {
	Start time.Time
	End   time.Time
}

type Schedule struct {
	Rules      []Rule
	Exceptions []Exception
}
