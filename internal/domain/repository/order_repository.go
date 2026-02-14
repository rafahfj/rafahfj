package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/rafahfj/laundryku-backend/internal/domain/entity"
)

type OrderRepository interface {
	Create(ctx context.Context, order *entity.Order) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Order, error)
	GetByTrackingCode(ctx context.Context, trackingCode string) (*entity.Order, error)
	GetByTrackingCodeAndPhone(ctx context.Context, trackingCode, phone string) (*entity.Order, error)
	GetByTenantID(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]*entity.Order, error)
	Update(ctx context.Context, order *entity.Order) error
	CountByTenantIDAndMonth(ctx context.Context, tenantID uuid.UUID, year, month int) (int, error)
}

type OrderItemRepository interface {
	CreateBatch(ctx context.Context, items []*entity.OrderItem) error
	GetByOrderID(ctx context.Context, orderID uuid.UUID) ([]*entity.OrderItem, error)
}
