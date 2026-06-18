package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/segmentio/kafka-go"
)

// Producer publishes events. The topic equals the event type; messages are
// keyed by tenant id to preserve per-tenant ordering within a topic.
type Producer interface {
	Publish(ctx context.Context, evt Event) error
	Close() error
}

// KafkaProducer is the segmentio/kafka-go-backed implementation.
type KafkaProducer struct {
	writer *kafka.Writer
}

// NewProducer constructs a producer for the given brokers.
func NewProducer(brokers []string) *KafkaProducer {
	return &KafkaProducer{writer: &kafka.Writer{
		Addr:                   kafka.TCP(brokers...),
		Balancer:               &kafka.Hash{},
		AllowAutoTopicCreation: true,
		RequiredAcks:           kafka.RequireAll,
		WriteTimeout:           10 * time.Second,
		MaxAttempts:            5,
	}}
}

// Publish marshals and writes the event to a topic named after its type.
func (p *KafkaProducer) Publish(ctx context.Context, evt Event) error {
	if evt.EventType == "" {
		return errors.New("kafka: event type is required")
	}
	value, err := json.Marshal(evt)
	if err != nil {
		return err
	}
	key := []byte(evt.TenantID)
	if len(key) == 0 {
		key = []byte(evt.EventID)
	}
	return p.writer.WriteMessages(ctx, kafka.Message{
		Topic: evt.EventType,
		Key:   key,
		Value: value,
		Time:  evt.Timestamp,
	})
}

// Close flushes and closes the writer.
func (p *KafkaProducer) Close() error { return p.writer.Close() }

// NopProducer is a no-op producer used in local/dev runs and tests where no
// broker is configured. It satisfies the Producer interface and never errors.
type NopProducer struct{}

// Publish discards the event.
func (NopProducer) Publish(context.Context, Event) error { return nil }

// Close is a no-op.
func (NopProducer) Close() error { return nil }
