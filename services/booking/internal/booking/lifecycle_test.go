package booking

import (
	"errors"
	"testing"
	"time"
)

func TestBookingTransitions(t *testing.T) {
	start := time.Date(2030, 1, 2, 12, 0, 0, 0, time.UTC)
	expiry := start.Add(-2 * time.Hour)
	end := start.Add(time.Hour)
	early := expiry.Add(-time.Second)

	tests := []struct {
		name string
		from Status
		to   Status
		now  time.Time
		ok   bool
	}{
		{"confirm", StatusPending, StatusConfirmed, early, true},
		{"reject", StatusPending, StatusRejected, early, true},
		{"cancel pending", StatusPending, StatusCancelled, early, true},
		{"expire early", StatusPending, StatusExpired, early, false},
		{"expire on deadline", StatusPending, StatusExpired, expiry, true},
		{"late confirm", StatusPending, StatusConfirmed, expiry, false},
		{"late reject", StatusPending, StatusRejected, expiry, false},
		{"late cancel", StatusPending, StatusCancelled, expiry, false},
		{"cancel confirmed", StatusConfirmed, StatusCancelled, start.Add(-time.Second), true},
		{"cancel at start", StatusConfirmed, StatusCancelled, start, false},
		{"reject confirmed", StatusConfirmed, StatusRejected, early, false},
		{"complete early", StatusConfirmed, StatusCompleted, start, false},
		{"complete at end", StatusConfirmed, StatusCompleted, end, true},
		{"duplicate confirm", StatusConfirmed, StatusConfirmed, early, false},
		{"rejected is final", StatusRejected, StatusConfirmed, early, false},
		{"cancelled is final", StatusCancelled, StatusConfirmed, early, false},
		{"expired is final", StatusExpired, StatusConfirmed, early, false},
		{"completed is final", StatusCompleted, StatusCancelled, early, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := Details{CreatedSnapshot: CreatedSnapshot{
				Status:           tt.from,
				PendingExpiresAt: expiry,
				StartsAt:         start,
				EndsAt:           end,
			}}
			err := b.CheckTransition(tt.to, tt.now)
			if tt.ok && err != nil {
				t.Fatal(err)
			}
			if !tt.ok && !errors.Is(err, ErrTransition) {
				t.Fatalf("expected ErrTransition, got %v", err)
			}
		})
	}
}
