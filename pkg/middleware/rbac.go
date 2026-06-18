package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/gocrm/pkg/apperror"
	"github.com/gocrm/pkg/ctxkeys"
	"github.com/gocrm/pkg/httpx"
)

// RequirePermission returns middleware that authorizes the request only if the
// authenticated caller holds the given permission code. It must run after the
// Authenticator middleware. RBAC is evaluated against the permission claims
// embedded in the access token.
func RequirePermission(code string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !hasPermission(c, code) {
			httpx.Abort(c, apperror.New(apperror.CodeForbidden, "You do not have permission to perform this action"))
			return
		}
		c.Next()
	}
}

// RequireAnyPermission authorizes if the caller holds at least one of codes.
func RequireAnyPermission(codes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		for _, code := range codes {
			if hasPermission(c, code) {
				c.Next()
				return
			}
		}
		httpx.Abort(c, apperror.New(apperror.CodeForbidden, "You do not have permission to perform this action"))
	}
}

func hasPermission(c *gin.Context, code string) bool {
	perms := ctxkeys.Permissions(c.Request.Context())
	if perms == nil {
		if v, ok := c.Get(CtxPermissions); ok {
			if p, ok := v.([]string); ok {
				perms = p
			}
		}
	}
	for _, p := range perms {
		if p == code || p == "*" {
			return true
		}
	}
	return false
}
