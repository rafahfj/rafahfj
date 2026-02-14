package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/rafahfj/laundryku-backend/internal/domain/entity"
)

type PlanRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Plan, error)
	GetByCode(ctx context.Context, code entity.PlanCode) (*entity.Plan, error)
	GetAll(ctx context.Context) ([]*entity.Plan, error)
	GetActivePlans(ctx context.Context) ([]*entity.Plan, error)
}

type PlanPricingRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*entity.PlanPricing, error)
	GetBySkuID(ctx context.Context, skuID string) (*entity.PlanPricing, error)
	GetByPlanID(ctx context.Context, planID uuid.UUID) ([]*entity.PlanPricing, error)
	GetActivePricing(ctx context.Context) ([]*entity.PlanPricing, error)
}
