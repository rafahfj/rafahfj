package usecase

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/rafahfj/laundryku-backend/internal/domain/entity"
	"github.com/rafahfj/laundryku-backend/internal/domain/repository"
)

type OrderUsecase struct {
	orderRepo     repository.OrderRepository
	orderItemRepo repository.OrderItemRepository
	tenantRepo    repository.TenantRepository
}

func NewOrderUsecase(
	orderRepo repository.OrderRepository,
	orderItemRepo repository.OrderItemRepository,
	tenantRepo repository.TenantRepository,
) *OrderUsecase {
	return &OrderUsecase{
		orderRepo:     orderRepo,
		orderItemRepo: orderItemRepo,
		tenantRepo:    tenantRepo,
	}
}

type PublicOrderTrackingResponse struct {
	TrackingCode    string               `json:"tracking_code"`
	TenantName      string               `json:"tenant_name"`
	CustomerName    string               `json:"customer_name"`
	CustomerPhone   string               `json:"customer_phone"`
	Status          string               `json:"status"`
	StatusLabel     string               `json:"status_label"`
	CreatedAt       string               `json:"created_at"`
	EstimatedDoneAt *string              `json:"estimated_done_at,omitempty"`
	Items           []*OrderItemResponse `json:"items"`
}

type OrderItemResponse struct {
	Name string  `json:"name"`
	Qty  float64 `json:"qty"`
	Unit string  `json:"unit"`
}

func (u *OrderUsecase) GetPublicOrderTracking(ctx context.Context, trackingCode, phone string) (*PublicOrderTrackingResponse, error) {
	if trackingCode == "" || phone == "" {
		return nil, fmt.Errorf("tracking code and phone are required")
	}

	order, err := u.orderRepo.GetByTrackingCodeAndPhone(ctx, trackingCode, phone)
	if err != nil {
		return nil, fmt.Errorf("order not found")
	}

	tenant, err := u.tenantRepo.GetByID(ctx, order.TenantID)
	if err != nil {
		return nil, fmt.Errorf("tenant not found")
	}

	items, _ := u.orderItemRepo.GetByOrderID(ctx, order.ID)

	var itemResponses []*OrderItemResponse
	for _, item := range items {
		itemResponses = append(itemResponses, &OrderItemResponse{
			Name: item.Name,
			Qty:  item.Qty,
			Unit: item.Unit,
		})
	}

	var estimatedDoneAt *string
	if order.EstimatedDoneAt != nil {
		formatted := order.EstimatedDoneAt.Format("2006-01-02T15:04:05Z")
		estimatedDoneAt = &formatted
	}

	maskedPhone := order.MaskCustomerPhone()

	return &PublicOrderTrackingResponse{
		TrackingCode:    order.TrackingCode,
		TenantName:      tenant.Name,
		CustomerName:    order.CustomerName,
		CustomerPhone:   maskedPhone,
		Status:          string(order.Status),
		StatusLabel:     order.StatusLabel,
		CreatedAt:       order.CreatedAt.Format("2006-01-02T15:04:05Z"),
		EstimatedDoneAt: estimatedDoneAt,
		Items:           itemResponses,
	}, nil
}

type TenantByCodeResponse struct {
	TenantName string `json:"tenant_name"`
}

func (u *OrderUsecase) GetTenantByTrackingCode(ctx context.Context, trackingCode string) (*TenantByCodeResponse, error) {
	order, err := u.orderRepo.GetByTrackingCode(ctx, trackingCode)
	if err != nil {
		return nil, fmt.Errorf("order not found")
	}

	tenant, err := u.tenantRepo.GetByID(ctx, order.TenantID)
	if err != nil {
		return nil, fmt.Errorf("tenant not found")
	}

	return &TenantByCodeResponse{
		TenantName: tenant.Name,
	}, nil
}
