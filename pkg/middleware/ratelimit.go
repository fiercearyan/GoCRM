package middleware

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gocrm/pkg/apperror"
	"github.com/gocrm/pkg/cache"
	"github.com/gocrm/pkg/ctxkeys"
	"github.com/gocrm/pkg/httpx"
	"github.com/gocrm/pkg/logger"
)

// RateLimiter implements a fixed-window rate limit backed by Redis. It is used
// to throttle abusive clients on sensitive endpoints (login/register) and
// globally per authenticated user.
type RateLimiter struct {
	cache  cache.Cache
	log    *logger.Logger
	limit  int
	window time.Duration
	prefix string
}

// NewRateLimiter builds a limiter allowing limit requests per window for a
// given logical scope (used in the Redis key prefix).
func NewRateLimiter(c cache.Cache, log *logger.Logger, scope string, limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{cache: c, log: log, limit: limit, window: window, prefix: "ratelimit:" + scope + ":"}
}

// ByIP limits by client IP — suitable for unauthenticated endpoints.
func (rl *RateLimiter) ByIP() gin.HandlerFunc {
	return rl.limited(func(c *gin.Context) string { return c.ClientIP() })
}

// ByUser limits by authenticated user id, falling back to IP when anonymous.
func (rl *RateLimiter) ByUser() gin.HandlerFunc {
	return rl.limited(func(c *gin.Context) string {
		if uid := ctxkeys.UserID(c.Request.Context()); uid != "" {
			return uid
		}
		return c.ClientIP()
	})
}

func (rl *RateLimiter) limited(keyFn func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Fail-open if no cache is configured (e.g. local dev without Redis).
		if rl.cache == nil {
			c.Next()
			return
		}
		key := rl.prefix + keyFn(c)
		count, err := rl.cache.Incr(c.Request.Context(), key, rl.window)
		if err != nil {
			// Never fail a request because the limiter store is unavailable;
			// log and allow, so Redis is not a hard dependency on the hot path.
			rl.log.Ctx(c.Request.Context()).Warn("rate limiter unavailable, allowing request", "error", err)
			c.Next()
			return
		}
		c.Header("X-RateLimit-Limit", strconv.Itoa(rl.limit))
		remaining := rl.limit - int(count)
		if remaining < 0 {
			remaining = 0
		}
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))
		if int(count) > rl.limit {
			httpx.Abort(c, apperror.New(apperror.CodeRateLimited, "Too many requests, please slow down"))
			return
		}
		c.Next()
	}
}
