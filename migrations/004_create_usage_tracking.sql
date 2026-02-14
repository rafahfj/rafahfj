-- Migration: 004_create_usage_tracking
-- Description: Create transaction_usage and subscription_audit_log tables

CREATE TABLE IF NOT EXISTS transaction_usage (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    usage_type      VARCHAR(30) NOT NULL
                    CHECK (usage_type IN ('order', 'export_report')),
    period_year     INTEGER NOT NULL,
    period_month    INTEGER NOT NULL,
    count           INTEGER NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (tenant_id, usage_type, period_year, period_month)
);

CREATE INDEX idx_usage_tenant_period
    ON transaction_usage(tenant_id, period_year, period_month);
CREATE INDEX idx_usage_type ON transaction_usage(usage_type);

-- Create subscription audit log
CREATE TABLE IF NOT EXISTS subscription_audit_log (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    subscription_id UUID REFERENCES user_subscriptions(id) ON DELETE SET NULL,
    event_type      VARCHAR(50) NOT NULL,
    event_source    VARCHAR(30) NOT NULL,
    payload         JSONB,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_tenant ON subscription_audit_log(tenant_id);
CREATE INDEX idx_audit_created ON subscription_audit_log(created_at);
CREATE INDEX idx_audit_event_type ON subscription_audit_log(event_type);
CREATE INDEX idx_audit_subscription ON subscription_audit_log(subscription_id);
