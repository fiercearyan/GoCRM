package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/gocrm/pkg/apperror"
	"github.com/gocrm/pkg/httpx"
	"github.com/gocrm/pkg/logger"
)

// Recovery converts any panic into a logged 500 error envelope, so a panic in
// a handler never crashes the process or leaks a stack trace to the client
// (Constitution: never panic for business logic; never leak internals).
func Recovery(log *logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				log.Ctx(c.Request.Context()).Error("panic recovered", "panic", r, "path", c.FullPath())
				httpx.Abort(c, apperror.New(apperror.CodeInternal, "An unexpected error occurred"))
			}
		}()
		c.Next()
	}
}
