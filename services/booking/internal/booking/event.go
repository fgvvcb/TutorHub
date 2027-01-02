package booking

import (
	"time"

	"github.com/google/uuid"
)

type EventPayload struct {
	BookingID        uuid.UUID  `json:"booking_id"`
	StudentID        uuid.UUID  `json:"student_id"`
	TutorID          uuid.UUID  `json:"tutor_id"`
	SubjectID        uuid.UUID  `json:"subject_id"`
	SubjectName      string     `json:"subject_name"`
	TutorName        string     `json:"tutor_name"`
	StartsAt         time.Time  `json:"starts_at"`
	EndsAt           time.Time  `json:"ends_at"`
	PriceMinor       int64      `json:"price_minor"`
	Currency         string     `json:"currency"`
	FromStatus       *Status    `json:"from_status"`
	Status           Status     `json:"status"`
	ActorID          *uuid.UUID `json:"actor_id"`
	ChangedAt        time.Time  `json:"changed_at"`
	PendingExpiresAt *time.Time `json:"pending_expires_at,omitempty"`
}

func NewEventPayload(
	b CreatedSnapshot, tutorName string, from *Status, actor *uuid.UUID, at time.Time,
) EventPayload {
	event := EventPayload{
		BookingID:   b.ID,
		StudentID:   b.StudentID,
		TutorID:     b.TutorID,
		SubjectID:   b.Subject.ID,
		SubjectName: b.Subject.Name,
		TutorName:   tutorName,
		StartsAt:    b.StartsAt,
		EndsAt:      b.EndsAt,
		PriceMinor:  b.Price.AmountMinor,
		Currency:    b.Price.Currency,
		FromStatus:  from,
		Status:      b.Status,
		ActorID:     actor,
		ChangedAt:   at.UTC(),
	}
	if b.Status == StatusPending {
		event.PendingExpiresAt = &b.PendingExpiresAt
	}
	return event
}
