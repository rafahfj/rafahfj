package entity

import (
	"time"

	"github.com/google/uuid"
)

type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"
	OrderStatusProcessing OrderStatus = "processing"
	OrderStatusReady      OrderStatus = "ready"
	OrderStatusCompleted  OrderStatus = "completed"
	OrderStatusCanceled   OrderStatus = "canceled"
)

type Order struct {
	ID              uuid.UUID   `json:"id"`
	TenantID        uuid.UUID   `json:"tenant_id"`
	TrackingCode    string      `json:"tracking_code"`
	CustomerName    string      `json:"customer_name"`
	CustomerPhone   string      `json:"customer_phone"`
	Status          OrderStatus `json:"status"`
	StatusLabel     string      `json:"status_label"`
	EstimatedDoneAt *time.Time  `json:"estimated_done_at,omitempty"`
	TotalAmount     int64       `json:"total_amount"`
	Notes           string      `json:"notes,omitempty"`
	CreatedAt       time.Time   `json:"created_at"`
	UpdatedAt       time.Time   `json:"updated_at"`
	Items           []OrderItem `json:"items,omitempty"`
}

type OrderItem struct {
	ID        uuid.UUID `json:"id"`
	OrderID   uuid.UUID `json:"order_id"`
	Name      string    `json:"name"`
	Qty       float64   `json:"qty"`
	Unit      string    `json:"unit"`
	Price     int64     `json:"price"`
	CreatedAt time.Time `json:"created_at"`
}

func (o *Order) MaskCustomerPhone() string {
	if len(o.CustomerPhone) <= 4 {
		return o.CustomerPhone
	}
	masked := o.CustomerPhone[:len(o.CustomerPhone)-4]
	for i := 0; i < len(masked); i++ {
		masked = "x" + masked[1:]
	}
	return masked + o.CustomerPhone[len(o.CustomerPhone)-4:]
}
