package middleware

import (
	"context"
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gocrm/pkg/apperror"
	"github.com/gocrm/pkg/cache"
	"github.com/gocrm/pkg/ctxkeys"
	"github.com/gocrm/pkg/httpx"
	"github.com/gocrm/pkg/jwt"
)

// Gin context keys for the authenticated identity.
const (
	CtxUserID      = "auth_user_id"
	CtxOrgID       = "auth_org_id"
	CtxRoles       = "auth_roles"
	CtxPermissions = "auth_permissions"
)

// Authenticator validates bearer access tokens. Because access tokens are
// self-contained (signed, carrying org + permission claims), every service can
// authorize locally with the shared verifier — no per-request call to the auth
// service is required. An optional revocation cache enforces logout/jti revocation.
type Authenticator struct {
	jwt   *jwt.Manager
	cache cache.Cache // optional; when nil, revocation is not checked
}

// NewAuthenticator builds an Authenticator. cache may be nil.
func NewAuthenticator(mgr *jwt.Manager, c cache.Cache) *Authenticator {
	return &Authenticator{jwt: mgr, cache: c}
}

// Required is middleware that rejects requests lacking a valid bearer token.
// On success it populates both the Gin context and the request context with
// the identity (user id, org id, roles, permissions).
func (a *Authenticator) Required() gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, err := bearerToken(c)
		if err != nil {
			httpx.Abort(c, err)
			return
		}
		claims, err := a.jwt.Parse(raw)
		if err != nil {
			if errors.Is(err, jwt.ErrExpired) {
				httpx.Abort(c, apperror.New(apperror.CodeTokenExpired, "Access token has expired"))
				return
			}
			httpx.Abort(c, apperror.New(apperror.CodeUnauthenticated, "Invalid access token"))
			return
		}

		if a.cache != nil && claims.ID != "" {
			if _, err := a.cache.Get(c.Request.Context(), revokedKey(claims.ID)); err == nil {
				httpx.Abort(c, apperror.New(apperror.CodeTokenRevoked, "Token has been revoked"))
				return
			}
		}

		c.Set(CtxUserID, claims.Subject)
		c.Set(CtxOrgID, claims.OrganizationID)
		c.Set(CtxRoles, claims.Roles)
		c.Set(CtxPermissions, claims.Permissions)

		ctx := c.Request.Context()
		ctx = ctxkeys.WithUserID(ctx, claims.Subject)
		ctx = ctxkeys.WithOrgID(ctx, claims.OrganizationID)
		ctx = ctxkeys.WithPermissions(ctx, claims.Permissions)
		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}

func bearerToken(c *gin.Context) (string, error) {
	h := c.GetHeader("Authorization")
	if h == "" {
		return "", apperror.New(apperror.CodeUnauthenticated, "Authorization header is required")
	}
	parts := strings.SplitN(h, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
		return "", apperror.New(apperror.CodeUnauthenticated, "Authorization header must be a Bearer token")
	}
	return parts[1], nil
}

func revokedKey(jti string) string { return "auth:revoked_jti:" + jti }

// IsRevoked is a convenience used by services to check revocation directly.
func IsRevoked(ctx context.Context, c cache.Cache, jti string) bool {
	if c == nil {
		return false
	}
	_, err := c.Get(ctx, revokedKey(jti))
	return err == nil
}
