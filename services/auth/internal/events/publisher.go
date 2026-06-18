// Package events adapts the Auth service to the Kafka event bus, building the
// standard envelope for each domain event. It implements service.Publisher.
package events

import (
	"context"

	"github.com/gocrm/pkg/ctxkeys"
	"github.com/gocrm/pkg/kafka"
	"github.com/gocrm/services/auth/internal/domain"
)

// Event type constants (see docs/EVENTS.md).
const (
	TypeUserCreated = "user.created"
	TypeUserUpdated = "user.updated"
	TypeUserDeleted = "user.deleted"
	TypeAuthLogin   = "auth.login"
	TypeAuthLogout  = "auth.logout"
)

// Publisher emits auth domain events to Kafka.
type Publisher struct {
	producer kafka.Producer
	source   string
}

// New constructs a Publisher bound to a producer and a source name.
func New(producer kafka.Producer, source string) *Publisher {
	return &Publisher{producer: producer, source: source}
}

func (p *Publisher) emit(ctx context.Context, eventType, tenantID, actorID string, payload any) error {
	evt, err := kafka.NewEvent(eventType, p.source, tenantID, actorID, ctxkeys.TraceID(ctx), payload)
	if err != nil {
		return err
	}
	return p.producer.Publish(ctx, evt)
}

// UserCreated emits user.created.
func (p *Publisher) UserCreated(ctx context.Context, u *domain.User) error {
	return p.emit(ctx, TypeUserCreated, u.OrganizationID, ctxkeys.UserID(ctx), map[string]any{
		"user_id":         u.ID,
		"organization_id": u.OrganizationID,
		"email":           u.Email,
		"roles":           u.Roles,
	})
}

// UserUpdated emits user.updated.
func (p *Publisher) UserUpdated(ctx context.Context, u *domain.User) error {
	return p.emit(ctx, TypeUserUpdated, u.OrganizationID, ctxkeys.UserID(ctx), map[string]any{
		"user_id":         u.ID,
		"organization_id": u.OrganizationID,
		"status":          string(u.Status),
	})
}

// LoginSucceeded emits auth.login.
func (p *Publisher) LoginSucceeded(ctx context.Context, u *domain.User, ip, userAgent string) error {
	return p.emit(ctx, TypeAuthLogin, u.OrganizationID, u.ID, map[string]any{
		"user_id":    u.ID,
		"ip":         ip,
		"user_agent": userAgent,
	})
}

// LoggedOut emits auth.logout.
func (p *Publisher) LoggedOut(ctx context.Context, userID, orgID string) error {
	return p.emit(ctx, TypeAuthLogout, orgID, userID, map[string]any{
		"user_id": userID,
	})
}
