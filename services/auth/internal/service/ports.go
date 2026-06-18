// Package service contains the application use cases for the Auth service. It
// declares the PORTS (interfaces) it needs from the outside world; concrete
// adapters (Postgres, Kafka, Redis) implement them. Dependencies point inward.
package service

import (
	"context"
	"time"

	"github.com/gocrm/pkg/pagination"
	"github.com/gocrm/services/auth/internal/domain"
)

// UserRepository is the persistence port for organizations, users, and roles.
type UserRepository interface {
	// CreateOrganizationWithOwner atomically creates the org and its owner user
	// and assigns the owner the system "owner" role, in a single transaction.
	CreateOrganizationWithOwner(ctx context.Context, org *domain.Organization, owner *domain.User, ownerRoleName string) error

	FindOrganizationBySlug(ctx context.Context, slug string) (*domain.Organization, error)

	FindUserByEmail(ctx context.Context, orgID, email string) (*domain.User, error)
	FindUserByID(ctx context.Context, orgID, id string) (*domain.User, error)
	CreateUser(ctx context.Context, u *domain.User) error
	UpdateUser(ctx context.Context, u *domain.User) error
	ListUsers(ctx context.Context, orgID string, p pagination.Params) ([]domain.User, int64, error)
	SetLastLogin(ctx context.Context, userID string, at time.Time) error

	ResolvePermissions(ctx context.Context, userID string) ([]string, error)
	ResolveRoleNames(ctx context.Context, userID string) ([]string, error)

	FindRoleByName(ctx context.Context, orgID, name string) (*domain.Role, error)
	FindRoleByID(ctx context.Context, orgID, id string) (*domain.Role, error)
	ListRoles(ctx context.Context, orgID string) ([]domain.Role, error)
	AssignRole(ctx context.Context, userID, roleID, assignedBy string) error
	RemoveRole(ctx context.Context, userID, roleID string) error
}

// TokenRepository is the persistence port for refresh tokens.
type TokenRepository interface {
	StoreRefreshToken(ctx context.Context, t *domain.RefreshToken) error
	FindRefreshTokenByHash(ctx context.Context, hash string) (*domain.RefreshToken, error)
	RevokeRefreshToken(ctx context.Context, id string) error
	RevokeAllForUser(ctx context.Context, userID string) error
}

// Publisher is the event port. Implemented over Kafka in production and as a
// no-op in local/dev runs.
type Publisher interface {
	UserCreated(ctx context.Context, u *domain.User) error
	UserUpdated(ctx context.Context, u *domain.User) error
	LoginSucceeded(ctx context.Context, u *domain.User, ip, userAgent string) error
	LoggedOut(ctx context.Context, userID, orgID string) error
}

// PasswordHasher abstracts bcrypt so the service is testable without the real
// (slow) hashing in unit tests.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash, password string) error
}

// Clock abstracts time for deterministic tests.
type Clock interface{ Now() time.Time }

// realClock is the production clock.
type realClock struct{}

func (realClock) Now() time.Time { return time.Now().UTC() }

// SystemClock returns the production clock.
func SystemClock() Clock { return realClock{} }
