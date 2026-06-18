package handler

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gocrm/pkg/cache"
	"github.com/gocrm/pkg/health"
	"github.com/gocrm/pkg/jwt"
	"github.com/gocrm/pkg/logger"
	"github.com/gocrm/pkg/middleware"
	"github.com/gocrm/pkg/observability"
)

// Permission codes enforced by the Auth API.
const (
	permUserRead   = "user:read"
	permUserManage = "user:manage"
	permRoleRead   = "role:read"
	permRoleManage = "role:manage"
)

// RouterDeps groups everything needed to build the HTTP router.
type RouterDeps struct {
	Auth         *AuthHandler
	Users        *UserHandler
	Logger       *logger.Logger
	JWT          *jwt.Manager
	Cache        cache.Cache
	Metrics      *observability.Metrics
	Health       *health.Checker
	CORSOrigins  []string
	LoginPerMin  int
	ServiceName  string
}

// NewRouter assembles the Gin engine with the full middleware stack and routes.
func NewRouter(d RouterDeps) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()

	// Cross-cutting middleware, outermost first.
	r.Use(middleware.RequestID())
	r.Use(middleware.Tracing(d.ServiceName))
	r.Use(middleware.Recovery(d.Logger))
	r.Use(middleware.AccessLog(d.Logger))
	r.Use(d.Metrics.Middleware())
	r.Use(middleware.CORS(d.CORSOrigins))

	// Operational endpoints (no auth).
	d.Health.Mount(r)

	authn := middleware.NewAuthenticator(d.JWT, d.Cache)
	loginLimiter := middleware.NewRateLimiter(d.Cache, d.Logger, "auth-login", d.LoginPerMin, time.Minute)

	v1 := r.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		{
			auth.POST("/register", loginLimiter.ByIP(), d.Auth.Register)
			auth.POST("/login", loginLimiter.ByIP(), d.Auth.Login)
			auth.POST("/refresh", d.Auth.Refresh)
			auth.POST("/logout", authn.Required(), d.Auth.Logout)
		}

		v1.GET("/me", authn.Required(), d.Users.Me)

		users := v1.Group("/users", authn.Required())
		{
			users.GET("", middleware.RequirePermission(permUserRead), d.Users.List)
			users.POST("", middleware.RequirePermission(permUserManage), d.Users.Invite)
			users.GET("/:id", middleware.RequirePermission(permUserRead), d.Users.Get)
			users.PATCH("/:id", middleware.RequirePermission(permUserManage), d.Users.Update)
			users.POST("/:id/roles", middleware.RequirePermission(permRoleManage), d.Users.AssignRole)
			users.DELETE("/:id/roles/:roleId", middleware.RequirePermission(permRoleManage), d.Users.RemoveRole)
		}

		roles := v1.Group("/roles", authn.Required())
		{
			roles.GET("", middleware.RequirePermission(permRoleRead), d.Users.ListRoles)
		}
	}

	return r
}
