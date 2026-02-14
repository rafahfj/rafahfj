package entity

import (
	"time"

	"github.com/google/uuid"
)

type SubscriptionStatus string

const (
	StatusActive       SubscriptionStatus = "active"
	StatusTrial        SubscriptionStatus = "trial"
	StatusGracePeriod  SubscriptionStatus = "grace_period"
	StatusOnHold       SubscriptionStatus = "on_hold"
	StatusCanceled     SubscriptionStatus = "canceled"
	StatusExpired      SubscriptionStatus = "expired"
)

type Subscription struct {
	ID                uuid.UUID          `json:"id"`
	TenantID          uuid.UUID          `json:"tenant_id"`
	PlanID            uuid.UUID          `json:"plan_id"`
	PlanPricingID     *uuid.UUID         `json:"plan_pricing_id,omitempty"`
	Status            SubscriptionStatus `json:"status"`
	PurchaseTokenHash string             `json:"-"`
	OrderID           string             `json:"order_id,omitempty"`
	GoogleProductID   string             `json:"google_product_id,omitempty"`
	StartedAt         time.Time          `json:"started_at"`
	ExpiresAt         *time.Time         `json:"expires_at,omitempty"`
	TrialUsed         bool               `json:"trial_used"`
	AutoRenewing      bool               `json:"auto_renewing"`
	CanceledAt        *time.Time         `json:"canceled_at,omitempty"`
	CreatedAt         time.Time          `json:"created_at"`
	UpdatedAt         time.Time          `json:"updated_at"`
}

func (s *Subscription) IsActive() bool {
	return s.Status == StatusActive || s.Status == StatusTrial || s.Status == StatusGracePeriod
}

func (s *Subscription) IsExpired() bool {
	if s.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*s.ExpiresAt)
}
