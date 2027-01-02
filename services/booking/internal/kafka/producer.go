package kafka

import (
	"context"
	"strings"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

type Producer struct {
	client *kgo.Client
}

func NewProducer(addresses string) (*Producer, error) {
	if strings.TrimSpace(addresses) == "" {
		addresses = "127.0.0.1:19092"
	}
	brokers := strings.Split(addresses, ",")
	for i := range brokers {
		brokers[i] = strings.TrimSpace(brokers[i])
	}

	client, err := kgo.NewClient(
		kgo.SeedBrokers(brokers...),
		kgo.ClientID("booking-outbox"),
		kgo.RequiredAcks(kgo.AllISRAcks()),
		kgo.MaxBufferedRecords(32),
		kgo.RecordDeliveryTimeout(8*time.Second),
		kgo.ProduceRequestTimeout(5*time.Second),
		kgo.DialTimeout(3*time.Second),
	)
	if err != nil {
		return nil, err
	}
	return &Producer{client: client}, nil
}

func (p *Producer) Send(ctx context.Context, topic, key string, value []byte) error {
	done := make(chan error, 1)
	record := &kgo.Record{Topic: topic, Key: []byte(key), Value: value}
	p.client.Produce(ctx, record, func(_ *kgo.Record, err error) {
		done <- err
	})

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (p *Producer) Close() {
	p.client.Close()
}
