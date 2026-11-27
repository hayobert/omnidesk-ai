package main

import (
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	commonconfig "github.com/hayobert/omnidesk-ai/internal/common/config"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/common/infra"
	"github.com/hayobert/omnidesk-ai/internal/common/middleware"
	"github.com/hayobert/omnidesk-ai/internal/handler"
	"gorm.io/gorm"
)

type healthResponse struct {
	Status    string `json:"status"`
	Service   string `json:"service"`
	Timestamp string `json:"timestamp"`
}

// routeDeps carries the shared dependencies for the per-module route
// registration helpers. Each helper owns one group of related routes.
type routeDeps struct {
	a             *App
	api           *gin.RouterGroup
	db            *gorm.DB
	auth          gin.HandlerFunc
	require       func(string) gin.HandlerFunc
	requireWithDB func(*gorm.DB, string) gin.HandlerFunc
}

func newRouter(a *App) *gin.Engine {
	if os.Getenv("APP_ENV") == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else if gin.Mode() == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	db := a.DB
	log := a.Log
	appName := a.Config.AppName
	authMiddleware := middleware.NewAuthMiddleware().Handle()
	// RBAC 权限中间件为无依赖函数，按请求从 context 创建业务 Logic。
	require := func(permission string) gin.HandlerFunc {
		return handler.RequirePermission(permission)
	}
	requireWithDB := func(db *gorm.DB, permission string) gin.HandlerFunc {
		return handler.RequirePermissionWithDB(db, permission)
	}

	r := gin.New()
	r.HandleMethodNotAllowed = true
	// Do not trust arbitrary X-Forwarded-For headers. Configure a trusted proxy
	// CIDR explicitly at the edge if deployment topology requires it.
	_ = r.SetTrustedProxies(nil)
	r.Use(middleware.RequestContext())
	r.Use(middleware.Infra(infra.Infra{DB: a.DB, Redis: a.Redis, Storage: a.Storage, Config: commonconfig.Config(a.Config)}))
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.Recovery())
	r.Use(middleware.RequestID())
	r.Use(a.metricsHandler.Middleware())
	r.Use(middleware.AccessLog(log))
	r.GET("/metrics", a.metricsHandler.MetricsHandler(os.Getenv("METRICS_TOKEN")))

	r.GET("/healthz", func(c *gin.Context) {
		commonhttp.OK(c, http.StatusOK, healthResponse{
			Status: "ok", Service: appName, Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		})
	})

	r.GET("/readyz", func(c *gin.Context) {
		sqlDB, err := db.DB()
		if err != nil {
			commonhttp.Error(c, http.StatusServiceUnavailable, "NOT_READY", "database connection is unavailable")
			return
		}
		if err := sqlDB.PingContext(c.Request.Context()); err != nil {
			commonhttp.Error(c, http.StatusServiceUnavailable, "NOT_READY", "postgres is unavailable")
			return
		}
		if err := a.channelHandler.RedisReady(c.Request.Context()); err != nil {
			commonhttp.Error(c, http.StatusServiceUnavailable, "NOT_READY", "redis is unavailable")
			return
		}
		commonhttp.OK(c, http.StatusOK, gin.H{"status": "ready"})
	})

	api := r.Group("/api/v1")
	authRoutes := api.Group("/auth")
	authRoutes.POST("/register", middleware.RateLimit(5, time.Minute), a.authHandler.Register)
	authRoutes.POST("/login", middleware.RateLimit(10, time.Minute), a.authHandler.Login)
	authRoutes.POST("/refresh", middleware.RateLimit(30, time.Minute), a.authHandler.Refresh)
	authRoutes.POST("/logout", middleware.RateLimit(30, time.Minute), a.authHandler.Logout)
	protected := api.Group("")
	protected.Use(authMiddleware, middleware.Tenant(db))
	protected.GET("/auth/me", a.authHandler.Me)
	protected.GET("/auth/workspaces", a.authHandler.Workspaces)
	protected.POST("/auth/switch-tenant", a.authHandler.SwitchTenant)
	protected.PATCH("/auth/profile", a.authHandler.UpdateProfile)
	protected.POST("/auth/password", a.authHandler.ChangePassword)
	protected.PATCH("/settings/workspace", a.authHandler.RenameWorkspace)
	settingsRoutes := api.Group("/settings")
	settingsRoutes.Use(authMiddleware, middleware.Tenant(db))
	settingsRoutes.GET("", require("tenant.read"), a.settingsHandler.Get)
	settingsRoutes.PUT("", require("tenant.update"), a.settingsHandler.Put)
	// Public invitation acceptance uses a one-time tenant-bound token.
	api.POST("/invitations/accept", a.memberHandler.Accept)
	// Reusable workspace invitation links: public preview/registration, authenticated binding.
	api.GET("/invitations/preview", a.memberHandler.PreviewInvitation)
	api.POST("/invitations/redeem", a.memberHandler.RedeemInvitation)
	api.POST("/invitations/bind", authMiddleware, a.memberHandler.BindInvitation)

	d := routeDeps{
		a: a, api: api, db: db, auth: authMiddleware,
		require: require, requireWithDB: requireWithDB,
	}
	d.registerCustomers()
	d.registerMarketing()
	d.registerChannels()
	d.registerAI()
	d.registerConversations()
	d.registerWorkspace()

	api.GET("/system/info", func(c *gin.Context) {
		commonhttp.OK(c, http.StatusOK, gin.H{"service": appName, "version": "0.1.0"})
	})

	r.NoRoute(func(c *gin.Context) {
		commonhttp.Error(c, http.StatusNotFound, "NOT_FOUND", "resource not found")
	})
	r.NoMethod(func(c *gin.Context) {
		commonhttp.Error(c, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
	})
	return r
}
