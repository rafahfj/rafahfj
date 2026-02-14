package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/rafahfj/laundryku-backend/internal/domain/entity"
)

type SubscriptionRepository interface {
	Create(ctx context.Context, sub *entity.Subscription) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Subscription, error)
	GetActiveByTenantID(ctx context.Context, tenantID uuid.UUID) (*entity.Subscription, error)
	GetByPurchaseTokenHash(ctx context.Context, tokenHash string) (*entity.Subscription, error)
	Update(ctx context.Context, sub *entity.Subscription) error
	GetExpiredSubscriptions(ctx context.Context) ([]*entity.Subscription, error)
	GetSubscriptionsByStatus(ctx context.Context, status entity.SubscriptionStatus) ([]*entity.Subscription, error)
}

type UsageRepository interface {
	GetOrCreate(ctx context.Context, tenantID uuid.UUID, usageType entity.UsageType, year, month int) (*entity.TransactionUsage, error)
	Increment(ctx context.Context, tenantID uuid.UUID, usageType entity.UsageType, year, month int) error
	GetCurrentMonth(ctx context.Context, tenantID uuid.UUID, usageType entity.UsageType) (*entity.TransactionUsage, error)
	ResetForNewPeriod(ctx context.Context, year, month int) error
}

type AuditLogRepository interface {
	Create(ctx context.Context, log *entity.SubscriptionAuditLog) error
	GetByTenantID(ctx context.Context, tenantID uuid.UUID, limit int) ([]*entity.SubscriptionAuditLog, error)
	GetBySubscriptionID(ctx context.Context, subscriptionID uuid.UUID, limit int) ([]*entity.SubscriptionAuditLog, error)
}
