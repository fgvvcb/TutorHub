package booking

import (
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	StatusPending   Status = "PENDING"
	StatusConfirmed Status = "CONFIRMED"
	StatusRejected  Status = "REJECTED"
	StatusCancelled Status = "CANCELLED"
	StatusExpired   Status = "EXPIRED"
	StatusCompleted Status = "COMPLETED"
)

type CreateInput struct {
	StudentID       uuid.UUID
	TutorID         uuid.UUID
	SubjectID       uuid.UUID
	StartsAt        time.Time
	DurationMinutes int

	IdempotencyKey string
	CorrelationID  string
}

type Offer struct {
	TutorID         uuid.UUID
	TutorName       string
	SubjectID       uuid.UUID
	SubjectName     string
	PriceMinor      int64
	Currency        string
	DurationMinutes int
}

type Booking struct {
	ID        uuid.UUID
	StudentID uuid.UUID
	TutorID   uuid.UUID
	SubjectID uuid.UUID

	Status Status

	StartsAt time.Time
	EndsAt   time.Time

	PriceMinor int64
	Currency   string

	SubjectName string
	TutorName   string

	PendingExpiresAt time.Time
}

type CreateCommand struct {
	Booking Booking

	IdempotencyKey string
	RequestHash    []byte
	CorrelationID  string

	MinLead    time.Duration
	PendingTTL time.Duration
}

type CreateResult struct {
	StatusCode int
	Body       []byte
	Replayed   bool
}

type CreatedSnapshot struct {
	ID               uuid.UUID       `json:"id"`
	Status           Status          `json:"status"`
	StudentID        uuid.UUID       `json:"student_id"`
	TutorID          uuid.UUID       `json:"tutor_id"`
	Subject          SubjectSnapshot `json:"subject"`
	Price            PriceSnapshot   `json:"price"`
	StartsAt         time.Time       `json:"starts_at"`
	EndsAt           time.Time       `json:"ends_at"`
	PendingExpiresAt time.Time       `json:"pending_expires_at"`
}

type SubjectSnapshot struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type PriceSnapshot struct {
	AmountMinor int64  `json:"amount_minor"`
	Currency    string `json:"currency"`
}

func NewCreatedSnapshot(b Booking) CreatedSnapshot {
	return CreatedSnapshot{
		ID:        b.ID,
		Status:    b.Status,
		StudentID: b.StudentID,
		TutorID:   b.TutorID,

		Subject: SubjectSnapshot{
			ID:   b.SubjectID,
			Name: b.SubjectName,
		},

		Price: PriceSnapshot{
			AmountMinor: b.PriceMinor,
			Currency:    b.Currency,
		},

		StartsAt:         b.StartsAt,
		EndsAt:           b.EndsAt,
		PendingExpiresAt: b.PendingExpiresAt,
	}
}
