package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rafahfj/laundryku-backend/internal/delivery/http/handler"
	httpDelivery "github.com/rafahfj/laundryku-backend/internal/delivery/http"
	"github.com/rafahfj/laundryku-backend/internal/delivery/http/middleware"
	"github.com/rafahfj/laundryku-backend/internal/infrastructure/config"
	"github.com/rafahfj/laundryku-backend/internal/infrastructure/database"
	"github.com/rafahfj/laundryku-backend/internal/repository/postgres"
	"github.com/rafahfj/laundryku-backend/internal/usecase"
	"github.com/rafahfj/laundryku-backend/pkg/jwt"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	db, err := database.NewPostgresDB(cfg.GetDatabaseDSN())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	log.Println("✓ Database connected")

	jwtManager, err := jwt.NewJWTManager(
		cfg.JWT.PrivateKeyPath,
		cfg.JWT.PublicKeyPath,
		cfg.JWT.AccessExpiry,
		cfg.JWT.RefreshExpiry,
	)
	if err != nil {
		log.Fatalf("Failed to initialize JWT manager: %v", err)
	}

	log.Println("✓ JWT manager initialized")

	userRepo := postgres.NewUserRepository(db.DB)
	tenantRepo := postgres.NewTenantRepository(db.DB)
	refreshTokenRepo := postgres.NewRefreshTokenRepository(db.DB)
	planRepo := postgres.NewPlanRepository(db.DB)
	pricingRepo := postgres.NewPlanPricingRepository(db.DB)
	subscriptionRepo := postgres.NewSubscriptionRepository(db.DB)
	usageRepo := postgres.NewUsageRepository(db.DB)
	auditRepo := postgres.NewAuditLogRepository(db.DB)
	orderRepo := postgres.NewOrderRepository(db.DB)
	orderItemRepo := postgres.NewOrderItemRepository(db.DB)

	authUsecase := usecase.NewAuthUsecase(
		userRepo,
		tenantRepo,
		refreshTokenRepo,
		planRepo,
		subscriptionRepo,
		jwtManager,
	)

	subscriptionUsecase := usecase.NewSubscriptionUsecase(
		subscriptionRepo,
		planRepo,
		pricingRepo,
		usageRepo,
		auditRepo,
		tenantRepo,
	)

	orderUsecase := usecase.NewOrderUsecase(
		orderRepo,
		orderItemRepo,
		tenantRepo,
	)

	authHandler := handler.NewAuthHandler(authUsecase)
	subscriptionHandler := handler.NewSubscriptionHandler(subscriptionUsecase)
	orderHandler := handler.NewOrderHandler(orderUsecase)

	authMiddleware := middleware.NewAuthMiddleware(jwtManager)
	subscriptionGuard := middleware.NewSubscriptionGuard(
		subscriptionRepo,
		planRepo,
		usageRepo,
	)

	router := httpDelivery.NewRouter(
		authHandler,
		subscriptionHandler,
		orderHandler,
		authMiddleware,
		subscriptionGuard,
		cfg.RateLimit.Public,
		cfg.RateLimit.Authenticated,
	)

	engine := router.Setup()

	srv := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: engine,
	}

	go func() {
		log.Printf("✓ Server starting on port %s", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()

		for range ticker.C {
			ctx := context.Background()
			if err := subscriptionUsecase.CheckAndExpireSubscriptions(ctx); err != nil {
				log.Printf("Error checking expired subscriptions: %v", err)
			}
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited")
}
