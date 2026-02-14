package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rafahfj/laundryku-backend/internal/domain/entity"
	"github.com/rafahfj/laundryku-backend/internal/domain/repository"
)

type SubscriptionUsecase struct {
	subscriptionRepo repository.SubscriptionRepository
	planRepo         repository.PlanRepository
	pricingRepo      repository.PlanPricingRepository
	usageRepo        repository.UsageRepository
	auditRepo        repository.AuditLogRepository
	tenantRepo       repository.TenantRepository
}

func NewSubscriptionUsecase(
	subscriptionRepo repository.SubscriptionRepository,
	planRepo repository.PlanRepository,
	pricingRepo repository.PlanPricingRepository,
	usageRepo repository.UsageRepository,
	auditRepo repository.AuditLogRepository,
	tenantRepo repository.TenantRepository,
) *SubscriptionUsecase {
	return &SubscriptionUsecase{
		subscriptionRepo: subscriptionRepo,
		planRepo:         planRepo,
		pricingRepo:      pricingRepo,
		usageRepo:        usageRepo,
		auditRepo:        auditRepo,
		tenantRepo:       tenantRepo,
	}
}

type PlansResponse struct {
	Plans []*PlanDetail `json:"plans"`
}

type PlanDetail struct {
	Code     string                `json:"code"`
	Name     string                `json:"name"`
	Features entity.PlanFeatures   `json:"features"`
	Pricing  []*entity.PlanPricing `json:"pricing,omitempty"`
}

func (u *SubscriptionUsecase) GetPlans(ctx context.Context) (*PlansResponse, error) {
	plans, err := u.planRepo.GetActivePlans(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get plans: %w", err)
	}

	var planDetails []*PlanDetail
	for _, plan := range plans {
		detail := &PlanDetail{
			Code:     string(plan.Code),
			Name:     plan.Name,
			Features: plan.GetFeatures(),
		}

		if plan.Code == entity.PlanPro {
			pricing, err := u.pricingRepo.GetByPlanID(ctx, plan.ID)
			if err == nil {
				detail.Pricing = pricing
			}
		}

		planDetails = append(planDetails, detail)
	}

	return &PlansResponse{Plans: planDetails}, nil
}

type SubscriptionStatusResponse struct {
	PlanCode     string                 `json:"plan_code"`
	PlanName     string                 `json:"plan_name"`
	Status       string                 `json:"subscription_status"`
	SkuID        string                 `json:"sku_id,omitempty"`
	StartedAt    time.Time              `json:"started_at"`
	ExpiresAt    *time.Time             `json:"expires_at,omitempty"`
	AutoRenewing bool                   `json:"auto_renewing"`
	TrialUsed    bool                   `json:"trial_used"`
	Usage        *UsageData             `json:"usage"`
}

type UsageData struct {
	OrdersThisMonth  int  `json:"orders_this_month"`
	ExportsThisMonth int  `json:"exports_this_month"`
	MaxOrders        *int `json:"max_orders"`
	MaxExports       *int `json:"max_exports"`
}

func (u *SubscriptionUsecase) GetSubscriptionStatus(ctx context.Context, tenantID uuid.UUID) (*SubscriptionStatusResponse, error) {
	subscription, err := u.subscriptionRepo.GetActiveByTenantID(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get subscription: %w", err)
	}

	plan, err := u.planRepo.GetByID(ctx, subscription.PlanID)
	if err != nil {
		return nil, fmt.Errorf("failed to get plan: %w", err)
	}

	var skuID string
	if subscription.PlanPricingID != nil {
		pricing, err := u.pricingRepo.GetByID(ctx, *subscription.PlanPricingID)
		if err == nil {
			skuID = pricing.SkuID
		}
	}

	now := time.Now()
	orderUsage, _ := u.usageRepo.GetCurrentMonth(ctx, tenantID, entity.UsageTypeOrder)
	exportUsage, _ := u.usageRepo.GetCurrentMonth(ctx, tenantID, entity.UsageTypeExportReport)

	ordersCount := 0
	exportsCount := 0
	if orderUsage != nil {
		ordersCount = orderUsage.Count
	}
	if exportUsage != nil {
		exportsCount = exportUsage.Count
	}

	return &SubscriptionStatusResponse{
		PlanCode:     string(plan.Code),
		PlanName:     plan.Name,
		Status:       string(subscription.Status),
		SkuID:        skuID,
		StartedAt:    subscription.StartedAt,
		ExpiresAt:    subscription.ExpiresAt,
		AutoRenewing: subscription.AutoRenewing,
		TrialUsed:    subscription.TrialUsed,
		Usage: &UsageData{
			OrdersThisMonth:  ordersCount,
			ExportsThisMonth: exportsCount,
			MaxOrders:        plan.MaxOrders,
			MaxExports:       plan.MaxExports,
		},
	}, nil
}

type VerifyPurchaseRequest struct {
	PurchaseToken string `json:"purchase_token"`
	ProductID     string `json:"product_id"`
}

type VerifyPurchaseResponse struct {
	SubscriptionID uuid.UUID `json:"subscription_id"`
	PlanCode       string    `json:"plan_code"`
	Status         string    `json:"status"`
	ExpiresAt      time.Time `json:"expires_at"`
	AutoRenewing   bool      `json:"auto_renewing"`
}

func (u *SubscriptionUsecase) VerifyPurchase(ctx context.Context, tenantID uuid.UUID, req *VerifyPurchaseRequest) (*VerifyPurchaseResponse, error) {
	tokenHash := hashPurchaseToken(req.PurchaseToken)

	existing, _ := u.subscriptionRepo.GetByPurchaseTokenHash(ctx, tokenHash)
	if existing != nil {
		return nil, fmt.Errorf("purchase token already used")
	}

	pricing, err := u.pricingRepo.GetBySkuID(ctx, req.ProductID)
	if err != nil {
		return nil, fmt.Errorf("invalid product ID")
	}

	plan, err := u.planRepo.GetByID(ctx, pricing.PlanID)
	if err != nil {
		return nil, fmt.Errorf("plan not found")
	}

	expiresAt := time.Now().AddDate(0, pricing.DurationMonths, 0)

	currentSub, err := u.subscriptionRepo.GetActiveByTenantID(ctx, tenantID)
	if err == nil && currentSub != nil {
		currentSub.Status = entity.StatusExpired
		currentSub.UpdatedAt = time.Now()
		u.subscriptionRepo.Update(ctx, currentSub)
	}

	newSub := &entity.Subscription{
		ID:                uuid.New(),
		TenantID:          tenantID,
		PlanID:            plan.ID,
		PlanPricingID:     &pricing.ID,
		Status:            entity.StatusActive,
		PurchaseTokenHash: tokenHash,
		GoogleProductID:   req.ProductID,
		StartedAt:         time.Now(),
		ExpiresAt:         &expiresAt,
		TrialUsed:         false,
		AutoRenewing:      true,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	if err := u.subscriptionRepo.Create(ctx, newSub); err != nil {
		return nil, fmt.Errorf("failed to create subscription: %w", err)
	}

	auditLog := &entity.SubscriptionAuditLog{
		ID:             uuid.New(),
		TenantID:       tenantID,
		SubscriptionID: &newSub.ID,
		EventType:      "purchase",
		EventSource:    "client",
		CreatedAt:      time.Now(),
	}
	u.auditRepo.Create(ctx, auditLog)

	return &VerifyPurchaseResponse{
		SubscriptionID: newSub.ID,
		PlanCode:       string(plan.Code),
		Status:         string(newSub.Status),
		ExpiresAt:      *newSub.ExpiresAt,
		AutoRenewing:   newSub.AutoRenewing,
	}, nil
}

func (u *SubscriptionUsecase) CheckAndExpireSubscriptions(ctx context.Context) error {
	expiredSubs, err := u.subscriptionRepo.GetExpiredSubscriptions(ctx)
	if err != nil {
		return err
	}

	freePlan, err := u.planRepo.GetByCode(ctx, entity.PlanFree)
	if err != nil {
		return err
	}

	for _, sub := range expiredSubs {
		sub.Status = entity.StatusExpired
		sub.UpdatedAt = time.Now()
		u.subscriptionRepo.Update(ctx, sub)

		newFreeSub := &entity.Subscription{
			ID:           uuid.New(),
			TenantID:     sub.TenantID,
			PlanID:       freePlan.ID,
			Status:       entity.StatusActive,
			StartedAt:    time.Now(),
			TrialUsed:    sub.TrialUsed,
			AutoRenewing: false,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}
		u.subscriptionRepo.Create(ctx, newFreeSub)

		auditLog := &entity.SubscriptionAuditLog{
			ID:             uuid.New(),
			TenantID:       sub.TenantID,
			SubscriptionID: &sub.ID,
			EventType:      "downgrade_to_free",
			EventSource:    "cron",
			CreatedAt:      time.Now(),
		}
		u.auditRepo.Create(ctx, auditLog)
	}

	return nil
}

func hashPurchaseToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
