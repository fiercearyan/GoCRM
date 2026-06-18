// Package config loads the Auth service configuration from the environment.
// Required secrets (DATABASE_URL, JWT_SIGNING_KEY) cause a fail-fast error when
// missing — they are never defaulted or hardcoded.
package config

import (
	"errors"
	"time"

	pkgconfig "github.com/gocrm/pkg/config"
)

// Config is the fully-resolved Auth service configuration.
type Config struct {
	ServiceName   string
	HTTPAddr      string
	GRPCAddr      string
	DatabaseURL   string
	RedisAddr     string
	RedisPassword string
	RedisDB       int
	KafkaBrokers  []string
	JWTSigningKey string
	JWTIssuer     string
	AccessTTL     time.Duration
	RefreshTTL    time.Duration
	PermCacheTTL  time.Duration
	CORSOrigins   []string
	LoginPerMin   int
	BcryptCost    int
	OTLPEndpoint  string
	LogLevel      string
}

// Load reads and validates configuration from the environment.
func Load() (*Config, error) {
	dbURL, err := pkgconfig.MustString("DATABASE_URL")
	if err != nil {
		return nil, err
	}
	signingKey, err := pkgconfig.MustString("JWT_SIGNING_KEY")
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		ServiceName:   "auth-service",
		HTTPAddr:      pkgconfig.String("AUTH_HTTP_ADDR", ":8081"),
		GRPCAddr:      pkgconfig.String("AUTH_GRPC_ADDR", ":9091"),
		DatabaseURL:   dbURL,
		RedisAddr:     pkgconfig.String("REDIS_ADDR", ""),
		RedisPassword: pkgconfig.String("REDIS_PASSWORD", ""),
		RedisDB:       pkgconfig.Int("REDIS_DB", 0),
		KafkaBrokers:  pkgconfig.CSV("KAFKA_BROKERS", nil),
		JWTSigningKey: signingKey,
		JWTIssuer:     pkgconfig.String("JWT_ISSUER", "gocrm-auth"),
		AccessTTL:     pkgconfig.Duration("JWT_ACCESS_TTL", 15*time.Minute),
		RefreshTTL:    pkgconfig.Duration("JWT_REFRESH_TTL", 720*time.Hour),
		PermCacheTTL:  pkgconfig.Duration("AUTH_PERM_CACHE_TTL", 5*time.Minute),
		CORSOrigins:   pkgconfig.CSV("CORS_ALLOWED_ORIGINS", []string{"*"}),
		LoginPerMin:   pkgconfig.Int("RATE_LIMIT_LOGIN_PER_MIN", 10),
		BcryptCost:    pkgconfig.Int("BCRYPT_COST", 12),
		OTLPEndpoint:  pkgconfig.String("OTEL_EXPORTER_OTLP_ENDPOINT", ""),
		LogLevel:      pkgconfig.String("LOG_LEVEL", "info"),
	}

	if len(signingKey) < 16 {
		return nil, errors.New("config: JWT_SIGNING_KEY must be at least 16 characters")
	}
	return cfg, nil
}
