// Package cache is the Redis abstraction layer required by the Constitution.
// Callers depend on the Cache interface, not on go-redis directly, which keeps
// the infrastructure swappable and unit-testable. Every write requires an
// explicit TTL — there is no API to set a key without one.
package cache

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

// ErrMiss is returned by Get when the key is absent.
var ErrMiss = errors.New("cache: miss")

// Cache is the minimal caching surface used across services.
type Cache interface {
	Get(ctx context.Context, key string) (string, error)
	// Set stores value with a mandatory positive TTL.
	Set(ctx context.Context, key, value string, ttl time.Duration) error
	Delete(ctx context.Context, keys ...string) error
	// Incr atomically increments key and ensures a TTL is set (for rate limiting).
	Incr(ctx context.Context, key string, ttl time.Duration) (int64, error)
	Ping(ctx context.Context) error
	Close() error
}

// RedisCache is the go-redis-backed implementation.
type RedisCache struct {
	client *redis.Client
}

// NewRedis dials Redis at addr. It does not block on connectivity; use Ping.
func NewRedis(addr, password string, db int) *RedisCache {
	return &RedisCache{client: redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})}
}

// Get returns the value at key or ErrMiss.
func (c *RedisCache) Get(ctx context.Context, key string) (string, error) {
	v, err := c.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", ErrMiss
	}
	if err != nil {
		return "", err
	}
	return v, nil
}

// Set stores value with a positive TTL. A non-positive TTL is rejected to
// enforce the "every key must have a TTL" rule.
func (c *RedisCache) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	if ttl <= 0 {
		return errors.New("cache: TTL must be positive")
	}
	return c.client.Set(ctx, key, value, ttl).Err()
}

// Delete removes keys (used for explicit cache invalidation).
func (c *RedisCache) Delete(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}
	return c.client.Del(ctx, keys...).Err()
}

// Incr increments key and sets the TTL only on the first increment, so the
// fixed window starts at the first request and is not reset by later ones.
func (c *RedisCache) Incr(ctx context.Context, key string, ttl time.Duration) (int64, error) {
	n, err := c.client.Incr(ctx, key).Result()
	if err != nil {
		return 0, err
	}
	if n == 1 {
		if err := c.client.Expire(ctx, key, ttl).Err(); err != nil {
			return n, err
		}
	}
	return n, nil
}

// Ping verifies connectivity (used by readiness probes).
func (c *RedisCache) Ping(ctx context.Context) error { return c.client.Ping(ctx).Err() }

// Close releases the connection pool.
func (c *RedisCache) Close() error { return c.client.Close() }
