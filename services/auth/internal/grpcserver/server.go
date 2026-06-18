// Package grpcserver exposes the Auth service over gRPC for synchronous
// cross-service authorization (token validation, permission lookup, user read).
//
// The concrete implementation lives in server_enabled.go and is compiled only
// with the "grpc" build tag, because it depends on protoc-generated code
// (run `make proto` to generate it). The default build uses the no-op in
// server_disabled.go so the repository builds out of the box.
package grpcserver

import (
	"context"

	"github.com/gocrm/pkg/logger"
	"github.com/gocrm/services/auth/internal/domain"
)

// Introspector is the application surface the gRPC layer exposes. It is
// satisfied by composing AuthService + UserService in cmd/server.
type Introspector interface {
	ValidateToken(ctx context.Context, token string) (userID, orgID string, perms []string, err error)
	PermissionsFor(ctx context.Context, userID string) ([]string, error)
	GetUser(ctx context.Context, orgID, userID string) (*domain.User, error)
}

// Deps groups gRPC server dependencies.
type Deps struct {
	Addr         string
	Introspector Introspector
	Logger       *logger.Logger
}

// StopFunc gracefully stops the gRPC server.
type StopFunc func(context.Context) error
