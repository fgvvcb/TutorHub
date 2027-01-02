package booking

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestEventSnapshots(t *testing.T) {
	now := time.Now().UTC()
	b := CreatedSnapshot{
		ID:               uuid.New(),
		StudentID:        uuid.New(),
		TutorID:          uuid.New(),
		Subject:          SubjectSnapshot{ID: uuid.New(), Name: "Math"},
		Price:            PriceSnapshot{AmountMinor: 1000, Currency: "RUB"},
		Status:           StatusPending,
		PendingExpiresAt: now.Add(time.Hour),
	}
	created := NewEventPayload(b, "Tutor", nil, &b.StudentID, now)
	from := b.Status
	b.Status = StatusExpired
	expired := NewEventPayload(b, "Tutor", &from, nil, b.PendingExpiresAt)

	if created.FromStatus != nil || created.Status != StatusPending || created.PendingExpiresAt == nil ||
		!created.PendingExpiresAt.Equal(b.PendingExpiresAt) || created.ActorID == nil || *created.ActorID != b.StudentID {
		t.Fatal("wrong creation snapshot")
	}
	if expired.ActorID != nil || expired.Status != StatusExpired || expired.FromStatus == nil ||
		*expired.FromStatus != StatusPending || expired.PendingExpiresAt != nil {
		t.Fatal("wrong expiry snapshot")
	}
	for _, e := range []EventPayload{created, expired} {
		if e.BookingID != b.ID || e.SubjectID != b.Subject.ID || e.PriceMinor != b.Price.AmountMinor ||
			e.TutorName != "Tutor" || e.Currency != b.Price.Currency {
			t.Fatalf("inconsistent snapshot: %+v", e)
		}
	}
}
