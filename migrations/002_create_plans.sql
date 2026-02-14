-- Migration: 002_create_plans
-- Description: Create plans and plan_pricing tables

CREATE TABLE IF NOT EXISTS plans (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code            VARCHAR(20) NOT NULL UNIQUE,
    name            VARCHAR(50) NOT NULL,
    description     TEXT,
    max_orders      INTEGER,
    max_users       INTEGER NOT NULL DEFAULT 1,
    max_exports     INTEGER,
    has_branding    BOOLEAN NOT NULL DEFAULT TRUE,
    has_watermark   BOOLEAN NOT NULL DEFAULT TRUE,
    custom_logo     BOOLEAN NOT NULL DEFAULT FALSE,
    custom_qris     BOOLEAN NOT NULL DEFAULT FALSE,
    priority_support BOOLEAN NOT NULL DEFAULT FALSE,
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_plans_code ON plans(code);
CREATE INDEX idx_plans_active ON plans(is_active);

-- Seed plans data
INSERT INTO plans (code, name, description, max_orders, max_users, max_exports,
                   has_branding, has_watermark, custom_logo, custom_qris, priority_support)
VALUES
    ('free', 'Free Plan', 'Paket gratis dengan batasan fitur',
     100, 1, 3, TRUE, TRUE, FALSE, FALSE, FALSE),
    ('pro', 'Pro Plan', 'Paket premium tanpa batasan',
     NULL, NULL, NULL, FALSE, FALSE, TRUE, TRUE, TRUE)
ON CONFLICT (code) DO NOTHING;

-- Create plan_pricing table
CREATE TABLE IF NOT EXISTS plan_pricing (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    plan_id         UUID NOT NULL REFERENCES plans(id) ON DELETE CASCADE,
    sku_id          VARCHAR(100) NOT NULL UNIQUE,
    duration_months INTEGER NOT NULL,
    price_idr       BIGINT NOT NULL,
    original_price  BIGINT,
    discount_pct    INTEGER DEFAULT 0,
    badge_text      VARCHAR(50),
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_plan_pricing_sku ON plan_pricing(sku_id);
CREATE INDEX idx_plan_pricing_plan ON plan_pricing(plan_id);
CREATE INDEX idx_plan_pricing_active ON plan_pricing(is_active);

-- Seed pricing data
INSERT INTO plan_pricing (plan_id, sku_id, duration_months, price_idr, original_price, discount_pct, badge_text)
SELECT 
    (SELECT id FROM plans WHERE code='pro'),
    'laundryku_pro_1m',
    1,
    49000,
    NULL,
    0,
    NULL
WHERE NOT EXISTS (SELECT 1 FROM plan_pricing WHERE sku_id = 'laundryku_pro_1m');

INSERT INTO plan_pricing (plan_id, sku_id, duration_months, price_idr, original_price, discount_pct, badge_text)
SELECT 
    (SELECT id FROM plans WHERE code='pro'),
    'laundryku_pro_3m',
    3,
    125000,
    147000,
    15,
    'HEMAT 15%'
WHERE NOT EXISTS (SELECT 1 FROM plan_pricing WHERE sku_id = 'laundryku_pro_3m');

INSERT INTO plan_pricing (plan_id, sku_id, duration_months, price_idr, original_price, discount_pct, badge_text)
SELECT 
    (SELECT id FROM plans WHERE code='pro'),
    'laundryku_pro_6m',
    6,
    235000,
    294000,
    20,
    'HEMAT 20%'
WHERE NOT EXISTS (SELECT 1 FROM plan_pricing WHERE sku_id = 'laundryku_pro_6m');

INSERT INTO plan_pricing (plan_id, sku_id, duration_months, price_idr, original_price, discount_pct, badge_text)
SELECT 
    (SELECT id FROM plans WHERE code='pro'),
    'laundryku_pro_12m',
    12,
    412000,
    588000,
    30,
    'PALING HEMAT'
WHERE NOT EXISTS (SELECT 1 FROM plan_pricing WHERE sku_id = 'laundryku_pro_12m');
