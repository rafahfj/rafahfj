-- Migration: 003_create_subscriptions
-- Description: Create user_subscriptions table

CREATE TABLE IF NOT EXISTS user_subscriptions (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    plan_id             UUID NOT NULL REFERENCES plans(id),
    plan_pricing_id     UUID REFERENCES plan_pricing(id),
    status              VARCHAR(30) NOT NULL DEFAULT 'active'
                        CHECK (status IN (
                            'active',
                            'trial',
                            'grace_period',
                            'on_hold',
                            'canceled',
                            'expired'
                        )),
    purchase_token_hash VARCHAR(255),
    order_id            VARCHAR(255),
    google_product_id   VARCHAR(100),
    started_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at          TIMESTAMPTZ,
    trial_used          BOOLEAN NOT NULL DEFAULT FALSE,
    auto_renewing       BOOLEAN NOT NULL DEFAULT FALSE,
    canceled_at         TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_sub_tenant ON user_subscriptions(tenant_id);
CREATE INDEX idx_sub_status ON user_subscriptions(status);
CREATE INDEX idx_sub_expires ON user_subscriptions(expires_at);
CREATE INDEX idx_sub_token_hash ON user_subscriptions(purchase_token_hash);
CREATE INDEX idx_sub_plan ON user_subscriptions(plan_id);

-- Ensure only one active subscription per tenant
CREATE UNIQUE INDEX idx_sub_active_tenant
    ON user_subscriptions(tenant_id)
    WHERE status IN ('active', 'trial', 'grace_period');
