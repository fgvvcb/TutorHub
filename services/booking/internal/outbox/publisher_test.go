package outbox

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
)

type fakeStore struct {
	event *Event
	delay time.Duration
	calls int
}

func (s *fakeStore) Claim(context.Context) (*Event, error) {
	return s.event, nil
}

func (s *fakeStore) Finish(_ context.Context, _ *Event, delay time.Duration) error {
	s.delay = delay
	s.calls++
	return nil
}

type fakeSender struct {
	topic, key string
	body       []byte
	err        error
}

func (s *fakeSender) Send(_ context.Context, topic, key string, data []byte) error {
	s.topic, s.key, s.body = topic, key, data
	return s.err
}

func TestRetryKeepsOriginalEvent(t *testing.T) {
	id := uuid.New()
	event := &Event{
		ID:          uuid.New(),
		AggregateID: id,
		Type:        "booking.created",
		Version:     1,
		Attempt:     1,
		OccurredAt:  time.Now().UTC(),
		Payload:     json.RawMessage(`{"id":"` + id.String() + `","status":"PENDING","price":{"amount_minor":1200,"currency":"RUB"}}`),
	}
	store := &fakeStore{event: event}
	sender := &fakeSender{err: errors.New("offline")}
	p := NewPublisher(store, sender, slog.Default())
	ctx := context.Background()
	if _, err := p.publishOne(ctx); err == nil || store.calls != 1 || store.delay != 5*time.Second {
		t.Fatalf("expected retry, got delay=%v err=%v", store.delay, err)
	}
	first := sender.body
	event.Attempt++
	sender.err = nil
	if _, err := p.publishOne(ctx); err != nil || store.calls != 2 || store.delay != 0 {
		t.Fatalf("expected acknowledgment, got delay=%v err=%v", store.delay, err)
	}
	if sender.topic != Topic || sender.key != id.String() || !bytes.Equal(first, sender.body) {
		t.Fatal("unexpected topic, key or changed event")
	}
	var wire struct {
		ID      uuid.UUID `json:"event_id"`
		Payload struct {
			ID     uuid.UUID `json:"booking_id"`
			Price  int64     `json:"price_minor"`
			Status string    `json:"status"`
		} `json:"payload"`
	}
	if err := json.Unmarshal(sender.body, &wire); err != nil {
		t.Fatal(err)
	}
	if wire.ID != event.ID || wire.Payload.ID != id || wire.Payload.Price != 1200 || wire.Payload.Status != "PENDING" {
		t.Fatalf("unexpected event: %s", sender.body)
	}
}

func TestInvalidSnapshotIsNotAcknowledged(t *testing.T) {
	store := &fakeStore{event: &Event{
		Type: "booking.created", Version: 1, Attempt: 3, Payload: json.RawMessage(`{}`),
	}}
	sender := &fakeSender{}
	p := NewPublisher(store, sender, slog.Default())
	_, err := p.publishOne(context.Background())
	if err == nil || sender.body != nil || store.delay != time.Minute {
		t.Fatal("invalid snapshot should stay in the outbox")
	}
}
