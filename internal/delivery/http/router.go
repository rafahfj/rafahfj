package http

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rafahfj/laundryku-backend/internal/delivery/http/handler"
	"github.com/rafahfj/laundryku-backend/internal/delivery/http/middleware"
)

type Router struct {
	authHandler         *handler.AuthHandler
	subscriptionHandler *handler.SubscriptionHandler
	orderHandler        *handler.OrderHandler
	authMiddleware      *middleware.AuthMiddleware
	subscriptionGuard   *middleware.SubscriptionGuard
	publicRateLimiter   *middleware.RateLimiter
	authRateLimiter     *middleware.RateLimiter
}

func NewRouter(
	authHandler *handler.AuthHandler,
	subscriptionHandler *handler.SubscriptionHandler,
	orderHandler *handler.OrderHandler,
	authMiddleware *middleware.AuthMiddleware,
	subscriptionGuard *middleware.SubscriptionGuard,
	publicRateLimit int,
	authRateLimit int,
) *Router {
	return &Router{
		authHandler:         authHandler,
		subscriptionHandler: subscriptionHandler,
		orderHandler:        orderHandler,
		authMiddleware:      authMiddleware,
		subscriptionGuard:   subscriptionGuard,
		publicRateLimiter:   middleware.NewRateLimiter(publicRateLimit, time.Minute),
		authRateLimiter:     middleware.NewRateLimiter(authRateLimit, time.Minute),
	}
}

func (r *Router) Setup() *gin.Engine {
	router := gin.Default()

	v1 := router.Group("/v1")
	{
		auth := v1.Group("/auth")
		{
			auth.POST("/register", r.authHandler.Register)
			auth.POST("/login", r.authHandler.Login)
			auth.POST("/refresh", r.authHandler.RefreshToken)
			auth.POST("/logout", r.authHandler.Logout)
		}

		subscription := v1.Group("/subscription")
		{
			subscription.GET("/plans", r.subscriptionHandler.GetPlans)

			authenticated := subscription.Group("")
			authenticated.Use(r.authMiddleware.Authenticate())
			authenticated.Use(r.authRateLimiter.Limit())
			{
				authenticated.GET("/status", r.subscriptionHandler.GetStatus)
				authenticated.POST("/verify", r.subscriptionHandler.VerifyPurchase)
				authenticated.GET("/usage", r.subscriptionHandler.GetUsage)
			}
		}

		public := v1.Group("/public")
		public.Use(r.publicRateLimiter.Limit())
		{
			public.GET("/orders/track", r.orderHandler.TrackOrder)
			public.GET("/tenants/by-code", r.orderHandler.GetTenantByCode)
		}

		orders := v1.Group("/orders")
		orders.Use(r.authMiddleware.Authenticate())
		orders.Use(r.authRateLimiter.Limit())
		{
			orders.POST("", r.subscriptionGuard.CheckOrderLimit())
		}

		employees := v1.Group("/employees")
		employees.Use(r.authMiddleware.Authenticate())
		employees.Use(r.authRateLimiter.Limit())
		{
			employees.POST("", r.subscriptionGuard.RequireProPlan("employees"))
		}

		reports := v1.Group("/reports")
		reports.Use(r.authMiddleware.Authenticate())
		reports.Use(r.authRateLimiter.Limit())
		{
			reports.POST("/export", r.subscriptionGuard.CheckExportLimit())
		}

		settings := v1.Group("/settings")
		settings.Use(r.authMiddleware.Authenticate())
		settings.Use(r.authRateLimiter.Limit())
		{
			settings.PUT("/logo", r.subscriptionGuard.RequireProPlan("custom_logo"))
			settings.PUT("/qris", r.subscriptionGuard.RequireProPlan("custom_qris"))
		}
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	return router
}
