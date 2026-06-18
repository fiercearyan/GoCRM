// Command server is the Auth service entrypoint. It performs explicit
// dependency injection (no framework, no global state) and supports graceful
// shutdown of the HTTP server, gRPC server, and backing resources.
package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gocrm/pkg/cache"
	"github.com/gocrm/pkg/database"
	"github.com/gocrm/pkg/health"
	"github.com/gocrm/pkg/jwt"
	"github.com/gocrm/pkg/kafka"
	"github.com/gocrm/pkg/logger"
	"github.com/gocrm/pkg/observability"
	"github.com/gocrm/services/auth/internal/config"
	"github.com/gocrm/services/auth/internal/domain"
	"github.com/gocrm/services/auth/internal/events"
	"github.com/gocrm/services/auth/internal/grpcserver"
	"github.com/gocrm/services/auth/internal/handler"
	"github.com/gocrm/services/auth/internal/repository"
	"github.com/gocrm/services/auth/internal/security"
	"github.com/gocrm/services/auth/internal/service"
	"github.com/prometheus/client_golang/prometheus"
)

func main() {
	if err := run(); err != nil {
		// Last-resort: structured logger may not exist yet on early failure.
		println("fatal:", err.Error())
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	log := logger.New(cfg.ServiceName, cfg.LogLevel)
	rootCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Tracing (no-op when OTLP endpoint is unset).
	shutdownTracer, err := observability.InitTracer(rootCtx, cfg.ServiceName, cfg.OTLPEndpoint)
	if err != nil {
		return err
	}
	defer func() { _ = shutdownTracer(context.Background()) }()

	// Database.
	pool, err := database.NewPool(rootCtx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	repo := repository.New(pool)

	// Redis cache (optional).
	var c cache.Cache
	if cfg.RedisAddr != "" {
		rc := cache.NewRedis(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
		defer rc.Close()
		c = rc
	}

	// Kafka producer (no-op when no brokers configured).
	var producer kafka.Producer = kafka.NopProducer{}
	if len(cfg.KafkaBrokers) > 0 {
		kp := kafka.NewProducer(cfg.KafkaBrokers)
		defer kp.Close()
		producer = kp
	}

	// JWT.
	jwtMgr, err := jwt.NewManager(cfg.JWTSigningKey, cfg.JWTIssuer, cfg.AccessTTL)
	if err != nil {
		return err
	}

	// Application services (constructor injection).
	hasher := security.NewBcryptHasher(cfg.BcryptCost)
	publisher := events.New(producer, cfg.ServiceName)
	authSvc := service.NewAuthService(service.AuthDeps{
		Users:      repo,
		Tokens:     repo,
		Publisher:  publisher,
		Hasher:     hasher,
		JWT:        jwtMgr,
		Cache:      c,
		Clock:      service.SystemClock(),
		RefreshTTL: cfg.RefreshTTL,
		PermTTL:    cfg.PermCacheTTL,
	})
	userSvc := service.NewUserService(repo, publisher, hasher, c, service.SystemClock())

	// Observability + health.
	reg := prometheus.NewRegistry()
	metrics := observability.NewMetrics(reg, cfg.ServiceName)
	checker := health.New(reg)
	checker.Register("postgres", repo.Ping)
	if rc, ok := c.(*cache.RedisCache); ok {
		checker.Register("redis", rc.Ping)
	}

	router := handler.NewRouter(handler.RouterDeps{
		Auth:        handler.NewAuthHandler(authSvc),
		Users:       handler.NewUserHandler(userSvc),
		Logger:      log,
		JWT:         jwtMgr,
		Cache:       c,
		Metrics:     metrics,
		Health:      checker,
		CORSOrigins: cfg.CORSOrigins,
		LoginPerMin: cfg.LoginPerMin,
		ServiceName: cfg.ServiceName,
	})

	httpSrv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	// gRPC (no-op unless built with -tags grpc).
	stopGRPC, err := grpcserver.Start(rootCtx, grpcserver.Deps{
		Addr:         cfg.GRPCAddr,
		Introspector: introspector{AuthService: authSvc, users: userSvc},
		Logger:       log,
	})
	if err != nil {
		return err
	}

	// Serve HTTP.
	serveErr := make(chan error, 1)
	go func() {
		log.Info("HTTP server listening", "addr", cfg.HTTPAddr)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErr <- err
		}
	}()

	select {
	case <-rootCtx.Done():
		log.Info("shutdown signal received")
	case err := <-serveErr:
		return err
	}

	// Graceful shutdown with a bounded deadline.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		log.Error("HTTP shutdown error", "error", err)
	}
	if err := stopGRPC(shutdownCtx); err != nil {
		log.Error("gRPC shutdown error", "error", err)
	}
	log.Info("shutdown complete")
	return nil
}

// introspector composes the application services into the gRPC Introspector
// surface (ValidateToken and PermissionsFor come from the embedded AuthService).
type introspector struct {
	*service.AuthService
	users *service.UserService
}

func (i introspector) GetUser(ctx context.Context, orgID, userID string) (*domain.User, error) {
	return i.users.Get(ctx, orgID, userID)
}
