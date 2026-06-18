package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/segmentio/kafka-go"
)

// Handler processes a decoded event. Returning an error causes the message NOT
// to be committed so it is redelivered (at-least-once). Handlers must therefore
// be idempotent (dedupe on Event.EventID).
type Handler func(ctx context.Context, evt Event) error

// Consumer reads events from a set of topics within a consumer group.
type Consumer struct {
	reader *kafka.Reader
}

// NewConsumer builds a group consumer subscribed to the given topics.
func NewConsumer(brokers []string, groupID string, topics []string) *Consumer {
	return &Consumer{reader: kafka.NewReader(kafka.ReaderConfig{
		Brokers:        brokers,
		GroupID:        groupID,
		GroupTopics:    topics,
		MinBytes:       1,
		MaxBytes:       10e6,
		CommitInterval: 0, // commit explicitly after successful handling
	})}
}

// Run consumes until ctx is cancelled. It commits offsets only after the
// handler succeeds, preserving at-least-once delivery.
func (c *Consumer) Run(ctx context.Context, h Handler) error {
	for {
		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return nil
			}
			return fmt.Errorf("kafka: fetch: %w", err)
		}
		var evt Event
		if err := json.Unmarshal(msg.Value, &evt); err != nil {
			// Poison message: commit to avoid an infinite redelivery loop.
			// A real deployment would route this to a dead-letter topic.
			_ = c.reader.CommitMessages(ctx, msg)
			continue
		}
		if err := h(ctx, evt); err != nil {
			// Do not commit; the message will be redelivered.
			continue
		}
		if err := c.reader.CommitMessages(ctx, msg); err != nil {
			return fmt.Errorf("kafka: commit: %w", err)
		}
	}
}

// Close closes the reader.
func (c *Consumer) Close() error { return c.reader.Close() }
