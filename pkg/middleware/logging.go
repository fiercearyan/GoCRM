package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gocrm/pkg/logger"
)

// AccessLog emits one structured log line per request with method, route,
// status, latency, and the correlation fields injected from the context.
func AccessLog(log *logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		route := c.FullPath()
		if route == "" {
			route = c.Request.URL.Path
		}
		log.Ctx(c.Request.Context()).Info("http_request",
			"method", c.Request.Method,
			"route", route,
			"status", c.Writer.Status(),
			"latency_ms", time.Since(start).Milliseconds(),
			"client_ip", c.ClientIP(),
		)
	}
}
