package entity

import (
	"time"

	"github.com/google/uuid"
)

type PlanCode string

const (
	PlanFree PlanCode = "free"
	PlanPro  PlanCode = "pro"
)

type Plan struct {
	ID              uuid.UUID `json:"id"`
	Code            PlanCode  `json:"code"`
	Name            string    `json:"name"`
	Description     string    `json:"description"`
	MaxOrders       *int      `json:"max_orders"`
	MaxUsers        int       `json:"max_users"`
	MaxExports      *int      `json:"max_exports"`
	HasBranding     bool      `json:"has_branding"`
	HasWatermark    bool      `json:"has_watermark"`
	CustomLogo      bool      `json:"custom_logo"`
	CustomQRIS      bool      `json:"custom_qris"`
	PrioritySupport bool      `json:"priority_support"`
	IsActive        bool      `json:"is_active"`
	CreatedAt       time.Time `json:"created_at"`
}

type PlanPricing struct {
	ID             uuid.UUID `json:"id"`
	PlanID         uuid.UUID `json:"plan_id"`
	SkuID          string    `json:"sku_id"`
	DurationMonths int       `json:"duration_months"`
	PriceIDR       int64     `json:"price_idr"`
	OriginalPrice  *int64    `json:"original_price,omitempty"`
	DiscountPct    int       `json:"discount_pct"`
	BadgeText      string    `json:"badge_text,omitempty"`
	IsActive       bool      `json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
}

type PlanFeatures struct {
	MaxOrders       *int `json:"max_orders"`
	MaxUsers        *int `json:"max_users"`
	MaxExports      *int `json:"max_exports"`
	HasBranding     bool `json:"has_branding"`
	HasWatermark    bool `json:"has_watermark"`
	CustomLogo      bool `json:"custom_logo"`
	CustomQRIS      bool `json:"custom_qris"`
	PrioritySupport bool `json:"priority_support"`
}

func (p *Plan) GetFeatures() PlanFeatures {
	var maxUsers *int
	if p.Code == PlanFree {
		maxUsers = &p.MaxUsers
	}

	return PlanFeatures{
		MaxOrders:       p.MaxOrders,
		MaxUsers:        maxUsers,
		MaxExports:      p.MaxExports,
		HasBranding:     p.HasBranding,
		HasWatermark:    p.HasWatermark,
		CustomLogo:      p.CustomLogo,
		CustomQRIS:      p.CustomQRIS,
		PrioritySupport: p.PrioritySupport,
	}
}
