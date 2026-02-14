package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rafahfj/laundryku-backend/internal/domain/entity"
	"github.com/rafahfj/laundryku-backend/internal/domain/repository"
)

type subscriptionRepository struct {
	db *sql.DB
}

func NewSubscriptionRepository(db *sql.DB) repository.SubscriptionRepository {
	return &subscriptionRepository{db: db}
}

func (r *subscriptionRepository) Create(ctx context.Context, sub *entity.Subscription) error {
	query := `
		INSERT INTO user_subscriptions (
			id, tenant_id, plan_id, plan_pricing_id, status, purchase_token_hash,
			order_id, google_product_id, started_at, expires_at, trial_used,
			auto_renewing, canceled_at, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`
	_, err := r.db.ExecContext(ctx, query,
		sub.ID, sub.TenantID, sub.PlanID, sub.PlanPricingID, sub.Status,
		sub.PurchaseTokenHash, sub.OrderID, sub.GoogleProductID, sub.StartedAt,
		sub.ExpiresAt, sub.TrialUsed, sub.AutoRenewing, sub.CanceledAt,
		sub.CreatedAt, sub.UpdatedAt,
	)
	return err
}

func (r *subscriptionRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Subscription, error) {
	query := `
		SELECT id, tenant_id, plan_id, plan_pricing_id, status, purchase_token_hash,
		       order_id, google_product_id, started_at, expires_at, trial_used,
		       auto_renewing, canceled_at, created_at, updated_at
		FROM user_subscriptions WHERE id = $1
	`
	return r.scanSubscription(r.db.QueryRowContext(ctx, query, id))
}

func (r *subscriptionRepository) GetActiveByTenantID(ctx context.Context, tenantID uuid.UUID) (*entity.Subscription, error) {
	query := `
		SELECT id, tenant_id, plan_id, plan_pricing_id, status, purchase_token_hash,
		       order_id, google_product_id, started_at, expires_at, trial_used,
		       auto_renewing, canceled_at, created_at, updated_at
		FROM user_subscriptions 
		WHERE tenant_id = $1 AND status IN ('active', 'trial', 'grace_period')
		ORDER BY created_at DESC LIMIT 1
	`
	return r.scanSubscription(r.db.QueryRowContext(ctx, query, tenantID))
}

func (r *subscriptionRepository) GetByPurchaseTokenHash(ctx context.Context, tokenHash string) (*entity.Subscription, error) {
	query := `
		SELECT id, tenant_id, plan_id, plan_pricing_id, status, purchase_token_hash,
		       order_id, google_product_id, started_at, expires_at, trial_used,
		       auto_renewing, canceled_at, created_at, updated_at
		FROM user_subscriptions WHERE purchase_token_hash = $1
	`
	return r.scanSubscription(r.db.QueryRowContext(ctx, query, tokenHash))
}

func (r *subscriptionRepository) Update(ctx context.Context, sub *entity.Subscription) error {
	query := `
		UPDATE user_subscriptions SET
			status = $1, expires_at = $2, auto_renewing = $3,
			canceled_at = $4, updated_at = $5
		WHERE id = $6
	`
	sub.UpdatedAt = time.Now()
	_, err := r.db.ExecContext(ctx, query,
		sub.Status, sub.ExpiresAt, sub.AutoRenewing,
		sub.CanceledAt, sub.UpdatedAt, sub.ID,
	)
	return err
}

func (r *subscriptionRepository) GetExpiredSubscriptions(ctx context.Context) ([]*entity.Subscription, error) {
	query := `
		SELECT id, tenant_id, plan_id, plan_pricing_id, status, purchase_token_hash,
		       order_id, google_product_id, started_at, expires_at, trial_used,
		       auto_renewing, canceled_at, created_at, updated_at
		FROM user_subscriptions 
		WHERE status IN ('active', 'trial', 'grace_period', 'canceled')
		  AND expires_at IS NOT NULL 
		  AND expires_at < NOW()
	`
	return r.querySubscriptions(ctx, query)
}

func (r *subscriptionRepository) GetSubscriptionsByStatus(ctx context.Context, status entity.SubscriptionStatus) ([]*entity.Subscription, error) {
	query := `
		SELECT id, tenant_id, plan_id, plan_pricing_id, status, purchase_token_hash,
		       order_id, google_product_id, started_at, expires_at, trial_used,
		       auto_renewing, canceled_at, created_at, updated_at
		FROM user_subscriptions WHERE status = $1
	`
	return r.querySubscriptions(ctx, query, status)
}

func (r *subscriptionRepository) scanSubscription(row *sql.Row) (*entity.Subscription, error) {
	sub := &entity.Subscription{}
	err := row.Scan(
		&sub.ID, &sub.TenantID, &sub.PlanID, &sub.PlanPricingID, &sub.Status,
		&sub.PurchaseTokenHash, &sub.OrderID, &sub.GoogleProductID, &sub.StartedAt,
		&sub.ExpiresAt, &sub.TrialUsed, &sub.AutoRenewing, &sub.CanceledAt,
		&sub.CreatedAt, &sub.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("subscription not found")
	}
	return sub, err
}

func (r *subscriptionRepository) querySubscriptions(ctx context.Context, query string, args ...interface{}) ([]*entity.Subscription, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []*entity.Subscription
	for rows.Next() {
		sub := &entity.Subscription{}
		if err := rows.Scan(
			&sub.ID, &sub.TenantID, &sub.PlanID, &sub.PlanPricingID, &sub.Status,
			&sub.PurchaseTokenHash, &sub.OrderID, &sub.GoogleProductID, &sub.StartedAt,
			&sub.ExpiresAt, &sub.TrialUsed, &sub.AutoRenewing, &sub.CanceledAt,
			&sub.CreatedAt, &sub.UpdatedAt,
		); err != nil {
			return nil, err
		}
		subs = append(subs, sub)
	}
	return subs, rows.Err()
}

type usageRepository struct {
	db *sql.DB
}

func NewUsageRepository(db *sql.DB) repository.UsageRepository {
	return &usageRepository{db: db}
}

func (r *usageRepository) GetOrCreate(ctx context.Context, tenantID uuid.UUID, usageType entity.UsageType, year, month int) (*entity.TransactionUsage, error) {
	query := `
		INSERT INTO transaction_usage (id, tenant_id, usage_type, period_year, period_month, count, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, 0, NOW(), NOW())
		ON CONFLICT (tenant_id, usage_type, period_year, period_month)
		DO UPDATE SET updated_at = NOW()
		RETURNING id, tenant_id, usage_type, period_year, period_month, count, created_at, updated_at
	`
	usage := &entity.TransactionUsage{}
	err := r.db.QueryRowContext(ctx, query, uuid.New(), tenantID, usageType, year, month).Scan(
		&usage.ID, &usage.TenantID, &usage.UsageType, &usage.PeriodYear,
		&usage.PeriodMonth, &usage.Count, &usage.CreatedAt, &usage.UpdatedAt,
	)
	return usage, err
}

func (r *usageRepository) Increment(ctx context.Context, tenantID uuid.UUID, usageType entity.UsageType, year, month int) error {
	query := `
		INSERT INTO transaction_usage (id, tenant_id, usage_type, period_year, period_month, count, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, 1, NOW(), NOW())
		ON CONFLICT (tenant_id, usage_type, period_year, period_month)
		DO UPDATE SET count = transaction_usage.count + 1, updated_at = NOW()
	`
	_, err := r.db.ExecContext(ctx, query, uuid.New(), tenantID, usageType, year, month)
	return err
}

func (r *usageRepository) GetCurrentMonth(ctx context.Context, tenantID uuid.UUID, usageType entity.UsageType) (*entity.TransactionUsage, error) {
	now := time.Now()
	return r.GetOrCreate(ctx, tenantID, usageType, now.Year(), int(now.Month()))
}

func (r *usageRepository) ResetForNewPeriod(ctx context.Context, year, month int) error {
	// This is handled automatically by GetOrCreate - new periods start at 0
	return nil
}

type auditLogRepository struct {
	db *sql.DB
}

func NewAuditLogRepository(db *sql.DB) repository.AuditLogRepository {
	return &auditLogRepository{db: db}
}

func (r *auditLogRepository) Create(ctx context.Context, log *entity.SubscriptionAuditLog) error {
	query := `
		INSERT INTO subscription_audit_log (id, tenant_id, subscription_id, event_type, event_source, payload, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	// Convert payload map to JSONB - for simplicity, we'll use a placeholder
	// In production, use proper JSON marshaling
	_, err := r.db.ExecContext(ctx, query,
		log.ID, log.TenantID, log.SubscriptionID, log.EventType,
		log.EventSource, nil, log.CreatedAt,
	)
	return err
}

func (r *auditLogRepository) GetByTenantID(ctx context.Context, tenantID uuid.UUID, limit int) ([]*entity.SubscriptionAuditLog, error) {
	query := `
		SELECT id, tenant_id, subscription_id, event_type, event_source, created_at
		FROM subscription_audit_log WHERE tenant_id = $1
		ORDER BY created_at DESC LIMIT $2
	`
	return r.queryLogs(ctx, query, tenantID, limit)
}

func (r *auditLogRepository) GetBySubscriptionID(ctx context.Context, subscriptionID uuid.UUID, limit int) ([]*entity.SubscriptionAuditLog, error) {
	query := `
		SELECT id, tenant_id, subscription_id, event_type, event_source, created_at
		FROM subscription_audit_log WHERE subscription_id = $1
		ORDER BY created_at DESC LIMIT $2
	`
	return r.queryLogs(ctx, query, subscriptionID, limit)
}

func (r *auditLogRepository) queryLogs(ctx context.Context, query string, args ...interface{}) ([]*entity.SubscriptionAuditLog, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []*entity.SubscriptionAuditLog
	for rows.Next() {
		log := &entity.SubscriptionAuditLog{}
		if err := rows.Scan(
			&log.ID, &log.TenantID, &log.SubscriptionID,
			&log.EventType, &log.EventSource, &log.CreatedAt,
		); err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	return logs, rows.Err()
}
