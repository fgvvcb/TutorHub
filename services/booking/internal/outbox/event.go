package outbox

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"

	"tutorhub/booking/internal/booking"
)

const Topic = "tutorhub.booking.events.v1"

type Event struct {
	ID            uuid.UUID       `json:"event_id"`
	Type          string          `json:"event_type"`
	Version       int             `json:"event_version"`
	Producer      string          `json:"producer"`
	AggregateID   uuid.UUID       `json:"aggregate_id"`
	OccurredAt    time.Time       `json:"occurred_at"`
	CorrelationID string          `json:"correlation_id"`
	Payload       json.RawMessage `json:"payload"`
	Attempt       int             `json:"-"`
	TutorName     string          `json:"-"`
}

func (e Event) Encode() ([]byte, error) {
	e.Producer = "booking-service"
	e.OccurredAt = e.OccurredAt.UTC()
	if e.Type == "booking.created" && e.Version == 1 {
		var b booking.CreatedSnapshot
		if err := json.Unmarshal(e.Payload, &b); err != nil {
			return nil, err
		}
		if b.ID != e.AggregateID || b.Status != booking.StatusPending {
			return nil, errors.New("inconsistent booking.created snapshot")
		}
		data, err := json.Marshal(map[string]any{
			"booking_id":         b.ID,
			"student_id":         b.StudentID,
			"tutor_id":           b.TutorID,
			"subject_id":         b.Subject.ID,
			"subject_name":       b.Subject.Name,
			"tutor_name":         e.TutorName,
			"starts_at":          b.StartsAt,
			"ends_at":            b.EndsAt,
			"price_minor":        b.Price.AmountMinor,
			"currency":           b.Price.Currency,
			"pending_expires_at": b.PendingExpiresAt,
			"from_status":        nil,
			"status":             b.Status,
			"actor_id":           b.StudentID,
			"changed_at":         e.OccurredAt,
		})
		if err != nil {
			return nil, err
		}
		e.Payload = data
	}
	return json.Marshal(e)
}
