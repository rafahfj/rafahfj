package entity

import (
	"time"

	"github.com/google/uuid"
)

type UsageType string

const (
	UsageTypeOrder        UsageType = "order"
	UsageTypeExportReport UsageType = "export_report"
)

type TransactionUsage struct {
	ID          uuid.UUID `json:"id"`
	TenantID    uuid.UUID `json:"tenant_id"`
	UsageType   UsageType `json:"usage_type"`
	PeriodYear  int       `json:"period_year"`
	PeriodMonth int       `json:"period_month"`
	Count       int       `json:"count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type SubscriptionAuditLog struct {
	ID             uuid.UUID              `json:"id"`
	TenantID       uuid.UUID              `json:"tenant_id"`
	SubscriptionID *uuid.UUID             `json:"subscription_id,omitempty"`
	EventType      string                 `json:"event_type"`
	EventSource    string                 `json:"event_source"`
	Payload        map[string]interface{} `json:"payload,omitempty"`
	CreatedAt      time.Time              `json:"created_at"`
}
