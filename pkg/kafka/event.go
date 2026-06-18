// Package kafka provides the standard event envelope plus thin producer and
// consumer abstractions used for the platform's event-driven communication.
package kafka

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Event is the mandatory envelope every message on the bus must use.
// event_id, event_type, timestamp, source, and payload are required by the
// Constitution; tenant_id, actor_id, trace_id, and version are GoCRM additions
// for multi-tenancy and traceability.
type Event struct {
	EventID   string          `json:"event_id"`
	EventType string          `json:"event_type"`
	Timestamp time.Time       `json:"timestamp"`
	Source    string          `json:"source"`
	Version   int             `json:"version"`
	TenantID  string          `json:"tenant_id,omitempty"`
	ActorID   string          `json:"actor_id,omitempty"`
	TraceID   string          `json:"trace_id,omitempty"`
	Payload   json.RawMessage `json:"payload"`
}

// NewEvent builds an envelope, marshaling payload and generating ids/timestamp.
func NewEvent(eventType, source, tenantID, actorID, traceID string, payload any) (Event, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return Event{}, err
	}
	return Event{
		EventID:   uuid.NewString(),
		EventType: eventType,
		Timestamp: time.Now().UTC(),
		Source:    source,
		Version:   1,
		TenantID:  tenantID,
		ActorID:   actorID,
		TraceID:   traceID,
		Payload:   raw,
	}, nil
}

// Decode unmarshals the payload into v.
func (e Event) Decode(v any) error { return json.Unmarshal(e.Payload, v) }
