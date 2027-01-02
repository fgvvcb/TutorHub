package outbox

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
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
}

func (e Event) Encode() ([]byte, error) {
	e.Producer = "booking-service"
	e.OccurredAt = e.OccurredAt.UTC()
	var payload struct {
		BookingID uuid.UUID `json:"booking_id"`
	}
	if err := json.Unmarshal(e.Payload, &payload); err != nil {
		return nil, err
	}
	if payload.BookingID == uuid.Nil || payload.BookingID != e.AggregateID {
		return nil, errors.New("inconsistent booking event")
	}
	return json.Marshal(e)
}
