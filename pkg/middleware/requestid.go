// Package middleware contains the shared Gin middleware implementing the
// platform's cross-cutting concerns: request id, recovery, logging, CORS,
// tracing, authentication, RBAC, and rate limiting.
package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/gocrm/pkg/ctxkeys"
	"github.com/google/uuid"
)

const headerRequestID = "X-Request-ID"

// RequestID ensures every request has a correlation id, propagating an
// inbound X-Request-ID or generating one, and stores it on the context.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader(headerRequestID)
		if id == "" {
			id = uuid.NewString()
		}
		c.Writer.Header().Set(headerRequestID, id)
		c.Request = c.Request.WithContext(ctxkeys.WithRequestID(c.Request.Context(), id))
		c.Next()
	}
}
