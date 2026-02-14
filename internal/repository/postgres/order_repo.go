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

type orderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) repository.OrderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) Create(ctx context.Context, order *entity.Order) error {
	query := `
		INSERT INTO orders (
			id, tenant_id, tracking_code, customer_name, customer_phone,
			status, status_label, estimated_done_at, total_amount, notes,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`
	_, err := r.db.ExecContext(ctx, query,
		order.ID, order.TenantID, order.TrackingCode, order.CustomerName,
		order.CustomerPhone, order.Status, order.StatusLabel, order.EstimatedDoneAt,
		order.TotalAmount, order.Notes, order.CreatedAt, order.UpdatedAt,
	)
	return err
}

func (r *orderRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Order, error) {
	query := `
		SELECT id, tenant_id, tracking_code, customer_name, customer_phone,
		       status, status_label, estimated_done_at, total_amount, notes,
		       created_at, updated_at
		FROM orders WHERE id = $1
	`
	return r.scanOrder(r.db.QueryRowContext(ctx, query, id))
}

func (r *orderRepository) GetByTrackingCode(ctx context.Context, trackingCode string) (*entity.Order, error) {
	query := `
		SELECT id, tenant_id, tracking_code, customer_name, customer_phone,
		       status, status_label, estimated_done_at, total_amount, notes,
		       created_at, updated_at
		FROM orders WHERE tracking_code = $1
	`
	return r.scanOrder(r.db.QueryRowContext(ctx, query, trackingCode))
}

func (r *orderRepository) GetByTrackingCodeAndPhone(ctx context.Context, trackingCode, phone string) (*entity.Order, error) {
	query := `
		SELECT id, tenant_id, tracking_code, customer_name, customer_phone,
		       status, status_label, estimated_done_at, total_amount, notes,
		       created_at, updated_at
		FROM orders WHERE tracking_code = $1 AND customer_phone = $2
	`
	return r.scanOrder(r.db.QueryRowContext(ctx, query, trackingCode, phone))
}

func (r *orderRepository) GetByTenantID(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]*entity.Order, error) {
	query := `
		SELECT id, tenant_id, tracking_code, customer_name, customer_phone,
		       status, status_label, estimated_done_at, total_amount, notes,
		       created_at, updated_at
		FROM orders WHERE tenant_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3
	`
	return r.queryOrders(ctx, query, tenantID, limit, offset)
}

func (r *orderRepository) Update(ctx context.Context, order *entity.Order) error {
	query := `
		UPDATE orders SET
			status = $1, status_label = $2, estimated_done_at = $3,
			total_amount = $4, notes = $5, updated_at = $6
		WHERE id = $7
	`
	order.UpdatedAt = time.Now()
	_, err := r.db.ExecContext(ctx, query,
		order.Status, order.StatusLabel, order.EstimatedDoneAt,
		order.TotalAmount, order.Notes, order.UpdatedAt, order.ID,
	)
	return err
}

func (r *orderRepository) CountByTenantIDAndMonth(ctx context.Context, tenantID uuid.UUID, year, month int) (int, error) {
	query := `
		SELECT COUNT(*) FROM orders
		WHERE tenant_id = $1
		  AND EXTRACT(YEAR FROM created_at) = $2
		  AND EXTRACT(MONTH FROM created_at) = $3
	`
	var count int
	err := r.db.QueryRowContext(ctx, query, tenantID, year, month).Scan(&count)
	return count, err
}

func (r *orderRepository) scanOrder(row *sql.Row) (*entity.Order, error) {
	order := &entity.Order{}
	err := row.Scan(
		&order.ID, &order.TenantID, &order.TrackingCode, &order.CustomerName,
		&order.CustomerPhone, &order.Status, &order.StatusLabel, &order.EstimatedDoneAt,
		&order.TotalAmount, &order.Notes, &order.CreatedAt, &order.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("order not found")
	}
	return order, err
}

func (r *orderRepository) queryOrders(ctx context.Context, query string, args ...interface{}) ([]*entity.Order, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*entity.Order
	for rows.Next() {
		order := &entity.Order{}
		if err := rows.Scan(
			&order.ID, &order.TenantID, &order.TrackingCode, &order.CustomerName,
			&order.CustomerPhone, &order.Status, &order.StatusLabel, &order.EstimatedDoneAt,
			&order.TotalAmount, &order.Notes, &order.CreatedAt, &order.UpdatedAt,
		); err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}
	return orders, rows.Err()
}

type orderItemRepository struct {
	db *sql.DB
}

func NewOrderItemRepository(db *sql.DB) repository.OrderItemRepository {
	return &orderItemRepository{db: db}
}

func (r *orderItemRepository) CreateBatch(ctx context.Context, items []*entity.OrderItem) error {
	if len(items) == 0 {
		return nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `
		INSERT INTO order_items (id, order_id, name, qty, unit, price, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	stmt, err := tx.PrepareContext(ctx, query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, item := range items {
		if _, err := stmt.ExecContext(ctx,
			item.ID, item.OrderID, item.Name, item.Qty,
			item.Unit, item.Price, item.CreatedAt,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *orderItemRepository) GetByOrderID(ctx context.Context, orderID uuid.UUID) ([]*entity.OrderItem, error) {
	query := `
		SELECT id, order_id, name, qty, unit, price, created_at
		FROM order_items WHERE order_id = $1 ORDER BY created_at
	`
	rows, err := r.db.QueryContext(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*entity.OrderItem
	for rows.Next() {
		item := &entity.OrderItem{}
		if err := rows.Scan(
			&item.ID, &item.OrderID, &item.Name, &item.Qty,
			&item.Unit, &item.Price, &item.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
