package middleware

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rafahfj/laundryku-backend/internal/domain/entity"
	"github.com/rafahfj/laundryku-backend/internal/domain/repository"
	"github.com/rafahfj/laundryku-backend/pkg/response"
)

type SubscriptionGuard struct {
	subscriptionRepo repository.SubscriptionRepository
	planRepo         repository.PlanRepository
	usageRepo        repository.UsageRepository
}

func NewSubscriptionGuard(
	subscriptionRepo repository.SubscriptionRepository,
	planRepo repository.PlanRepository,
	usageRepo repository.UsageRepository,
) *SubscriptionGuard {
	return &SubscriptionGuard{
		subscriptionRepo: subscriptionRepo,
		planRepo:         planRepo,
		usageRepo:        usageRepo,
	}
}

func (g *SubscriptionGuard) CheckOrderLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID := GetTenantID(c)
		ctx := context.Background()

		subscription, err := g.subscriptionRepo.GetActiveByTenantID(ctx, tenantID)
		if err != nil {
			response.InternalError(c, "Failed to check subscription")
			c.Abort()
			return
		}

		plan, err := g.planRepo.GetByID(ctx, subscription.PlanID)
		if err != nil {
			response.InternalError(c, "Failed to get plan")
			c.Abort()
			return
		}

		if plan.MaxOrders == nil {
			c.Next()
			return
		}

		now := time.Now()
		usage, _ := g.usageRepo.GetCurrentMonth(ctx, tenantID, entity.UsageTypeOrder)

		currentCount := 0
		if usage != nil {
			currentCount = usage.Count
		}

		if currentCount >= *plan.MaxOrders {
			response.PlanLimitReached(c, string(plan.Code), "order_monthly", currentCount, *plan.MaxOrders)
			c.Abort()
			return
		}

		g.usageRepo.Increment(ctx, tenantID, entity.UsageTypeOrder, now.Year(), int(now.Month()))
		c.Next()
	}
}

func (g *SubscriptionGuard) CheckExportLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID := GetTenantID(c)
		ctx := context.Background()

		subscription, err := g.subscriptionRepo.GetActiveByTenantID(ctx, tenantID)
		if err != nil {
			response.InternalError(c, "Failed to check subscription")
			c.Abort()
			return
		}

		plan, err := g.planRepo.GetByID(ctx, subscription.PlanID)
		if err != nil {
			response.InternalError(c, "Failed to get plan")
			c.Abort()
			return
		}

		if plan.MaxExports == nil {
			c.Next()
			return
		}

		now := time.Now()
		usage, _ := g.usageRepo.GetCurrentMonth(ctx, tenantID, entity.UsageTypeExportReport)

		currentCount := 0
		if usage != nil {
			currentCount = usage.Count
		}

		if currentCount >= *plan.MaxExports {
			response.PlanLimitReached(c, string(plan.Code), "export_monthly", currentCount, *plan.MaxExports)
			c.Abort()
			return
		}

		g.usageRepo.Increment(ctx, tenantID, entity.UsageTypeExportReport, now.Year(), int(now.Month()))
		c.Next()
	}
}

func (g *SubscriptionGuard) RequireProPlan(feature string) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID := GetTenantID(c)
		ctx := context.Background()

		subscription, err := g.subscriptionRepo.GetActiveByTenantID(ctx, tenantID)
		if err != nil {
			response.InternalError(c, "Failed to check subscription")
			c.Abort()
			return
		}

		plan, err := g.planRepo.GetByID(ctx, subscription.PlanID)
		if err != nil {
			response.InternalError(c, "Failed to get plan")
			c.Abort()
			return
		}

		if plan.Code != entity.PlanPro {
			response.FeatureNotAvailable(c, string(plan.Code), feature)
			c.Abort()
			return
		}

		c.Next()
	}
}
