package availability

import (
	"time"

	"github.com/google/uuid"
)

type ExceptionKind string

const (
	KindAvailable   ExceptionKind = "AVAILABLE"
	KindUnavailable ExceptionKind = "UNAVAILABLE"
)

type TutorProfile struct {
	ID       uuid.UUID
	Timezone string
}

type Rule struct {
	TutorID    uuid.UUID
	Weekday    int
	LocalStart string
	LocalEnd   string
	Timezone   string
	ValidFrom  time.Time
	ValidUntil *time.Time
}

type RuleInput struct {
	Weekday    int
	LocalStart string
	LocalEnd   string
	ValidFrom  string
	ValidUntil *string
}

type Exception struct {
	ID       uuid.UUID
	TutorID  uuid.UUID
	StartsAt time.Time
	EndsAt   time.Time
	Kind     ExceptionKind
}

type CreateExceptionInput struct {
	StartsAt time.Time
	EndsAt   time.Time
	Kind     ExceptionKind
}
