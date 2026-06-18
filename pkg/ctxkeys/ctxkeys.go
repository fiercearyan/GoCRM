// Package ctxkeys defines the strongly-typed context keys used to propagate
// request-scoped values (request id, trace id, tenant, user, permissions)
// across layers. Using a private key type prevents collisions with keys
// defined in other packages.
package ctxkeys

import "context"

type contextKey string

const (
	requestIDKey   contextKey = "request_id"
	traceIDKey     contextKey = "trace_id"
	userIDKey      contextKey = "user_id"
	orgIDKey       contextKey = "organization_id"
	permissionsKey contextKey = "permissions"
)

// WithRequestID returns a copy of ctx carrying the request id.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

// RequestID extracts the request id, or "" if absent.
func RequestID(ctx context.Context) string { return stringFrom(ctx, requestIDKey) }

// WithTraceID returns a copy of ctx carrying the trace id.
func WithTraceID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, traceIDKey, id)
}

// TraceID extracts the trace id, or "" if absent.
func TraceID(ctx context.Context) string { return stringFrom(ctx, traceIDKey) }

// WithUserID returns a copy of ctx carrying the authenticated user id.
func WithUserID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, userIDKey, id)
}

// UserID extracts the authenticated user id, or "" if absent.
func UserID(ctx context.Context) string { return stringFrom(ctx, userIDKey) }

// WithOrgID returns a copy of ctx carrying the tenant (organization) id.
func WithOrgID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, orgIDKey, id)
}

// OrgID extracts the tenant id, or "" if absent.
func OrgID(ctx context.Context) string { return stringFrom(ctx, orgIDKey) }

// WithPermissions returns a copy of ctx carrying the caller's permission codes.
func WithPermissions(ctx context.Context, perms []string) context.Context {
	return context.WithValue(ctx, permissionsKey, perms)
}

// Permissions extracts the caller's permission codes, or nil if absent.
func Permissions(ctx context.Context) []string {
	if v, ok := ctx.Value(permissionsKey).([]string); ok {
		return v
	}
	return nil
}

func stringFrom(ctx context.Context, key contextKey) string {
	if v, ok := ctx.Value(key).(string); ok {
		return v
	}
	return ""
}
