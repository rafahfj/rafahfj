package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/rafahfj/laundryku-backend/internal/domain/entity"
	"github.com/rafahfj/laundryku-backend/internal/domain/repository"
)

type planRepository struct {
	db *sql.DB
}

func NewPlanRepository(db *sql.DB) repository.PlanRepository {
	return &planRepository{db: db}
}

func (r *planRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Plan, error) {
	query := `
		SELECT id, code, name, description, max_orders, max_users, max_exports,
		       has_branding, has_watermark, custom_logo, custom_qris, priority_support,
		       is_active, created_at
		FROM plans WHERE id = $1
	`
	plan := &entity.Plan{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&plan.ID, &plan.Code, &plan.Name, &plan.Description, &plan.MaxOrders,
		&plan.MaxUsers, &plan.MaxExports, &plan.HasBranding, &plan.HasWatermark,
		&plan.CustomLogo, &plan.CustomQRIS, &plan.PrioritySupport, &plan.IsActive, &plan.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("plan not found")
	}
	return plan, err
}

func (r *planRepository) GetByCode(ctx context.Context, code entity.PlanCode) (*entity.Plan, error) {
	query := `
		SELECT id, code, name, description, max_orders, max_users, max_exports,
		       has_branding, has_watermark, custom_logo, custom_qris, priority_support,
		       is_active, created_at
		FROM plans WHERE code = $1
	`
	plan := &entity.Plan{}
	err := r.db.QueryRowContext(ctx, query, code).Scan(
		&plan.ID, &plan.Code, &plan.Name, &plan.Description, &plan.MaxOrders,
		&plan.MaxUsers, &plan.MaxExports, &plan.HasBranding, &plan.HasWatermark,
		&plan.CustomLogo, &plan.CustomQRIS, &plan.PrioritySupport, &plan.IsActive, &plan.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("plan not found")
	}
	return plan, err
}

func (r *planRepository) GetAll(ctx context.Context) ([]*entity.Plan, error) {
	query := `
		SELECT id, code, name, description, max_orders, max_users, max_exports,
		       has_branding, has_watermark, custom_logo, custom_qris, priority_support,
		       is_active, created_at
		FROM plans ORDER BY code
	`
	return r.queryPlans(ctx, query)
}

func (r *planRepository) GetActivePlans(ctx context.Context) ([]*entity.Plan, error) {
	query := `
		SELECT id, code, name, description, max_orders, max_users, max_exports,
		       has_branding, has_watermark, custom_logo, custom_qris, priority_support,
		       is_active, created_at
		FROM plans WHERE is_active = true ORDER BY code
	`
	return r.queryPlans(ctx, query)
}

func (r *planRepository) queryPlans(ctx context.Context, query string, args ...interface{}) ([]*entity.Plan, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var plans []*entity.Plan
	for rows.Next() {
		plan := &entity.Plan{}
		if err := rows.Scan(
			&plan.ID, &plan.Code, &plan.Name, &plan.Description, &plan.MaxOrders,
			&plan.MaxUsers, &plan.MaxExports, &plan.HasBranding, &plan.HasWatermark,
			&plan.CustomLogo, &plan.CustomQRIS, &plan.PrioritySupport, &plan.IsActive, &plan.CreatedAt,
		); err != nil {
			return nil, err
		}
		plans = append(plans, plan)
	}
	return plans, rows.Err()
}

type planPricingRepository struct {
	db *sql.DB
}

func NewPlanPricingRepository(db *sql.DB) repository.PlanPricingRepository {
	return &planPricingRepository{db: db}
}

func (r *planPricingRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.PlanPricing, error) {
	query := `
		SELECT id, plan_id, sku_id, duration_months, price_idr, original_price,
		       discount_pct, badge_text, is_active, created_at
		FROM plan_pricing WHERE id = $1
	`
	pricing := &entity.PlanPricing{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&pricing.ID, &pricing.PlanID, &pricing.SkuID, &pricing.DurationMonths,
		&pricing.PriceIDR, &pricing.OriginalPrice, &pricing.DiscountPct,
		&pricing.BadgeText, &pricing.IsActive, &pricing.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("pricing not found")
	}
	return pricing, err
}

func (r *planPricingRepository) GetBySkuID(ctx context.Context, skuID string) (*entity.PlanPricing, error) {
	query := `
		SELECT id, plan_id, sku_id, duration_months, price_idr, original_price,
		       discount_pct, badge_text, is_active, created_at
		FROM plan_pricing WHERE sku_id = $1
	`
	pricing := &entity.PlanPricing{}
	err := r.db.QueryRowContext(ctx, query, skuID).Scan(
		&pricing.ID, &pricing.PlanID, &pricing.SkuID, &pricing.DurationMonths,
		&pricing.PriceIDR, &pricing.OriginalPrice, &pricing.DiscountPct,
		&pricing.BadgeText, &pricing.IsActive, &pricing.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("pricing not found")
	}
	return pricing, err
}

func (r *planPricingRepository) GetByPlanID(ctx context.Context, planID uuid.UUID) ([]*entity.PlanPricing, error) {
	query := `
		SELECT id, plan_id, sku_id, duration_months, price_idr, original_price,
		       discount_pct, badge_text, is_active, created_at
		FROM plan_pricing WHERE plan_id = $1 ORDER BY duration_months
	`
	return r.queryPricing(ctx, query, planID)
}

func (r *planPricingRepository) GetActivePricing(ctx context.Context) ([]*entity.PlanPricing, error) {
	query := `
		SELECT id, plan_id, sku_id, duration_months, price_idr, original_price,
		       discount_pct, badge_text, is_active, created_at
		FROM plan_pricing WHERE is_active = true ORDER BY plan_id, duration_months
	`
	return r.queryPricing(ctx, query)
}

func (r *planPricingRepository) queryPricing(ctx context.Context, query string, args ...interface{}) ([]*entity.PlanPricing, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pricings []*entity.PlanPricing
	for rows.Next() {
		pricing := &entity.PlanPricing{}
		if err := rows.Scan(
			&pricing.ID, &pricing.PlanID, &pricing.SkuID, &pricing.DurationMonths,
			&pricing.PriceIDR, &pricing.OriginalPrice, &pricing.DiscountPct,
			&pricing.BadgeText, &pricing.IsActive, &pricing.CreatedAt,
		); err != nil {
			return nil, err
		}
		pricings = append(pricings, pricing)
	}
	return pricings, rows.Err()
}
