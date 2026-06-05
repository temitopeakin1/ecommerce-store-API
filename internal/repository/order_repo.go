package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/ecommerce-store/internal/models"
	"github.com/jackc/pgx/v5"
)

var ErrOrderNotFound = errors.New("order not found")

func (p *Postgres) CreateOrder(ctx context.Context, customerID int64, items []models.CreateOrderItem) (*models.Order, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var order models.Order
	err = tx.QueryRow(ctx,
		`INSERT INTO orders (customer_id, status) VALUES ($1, $2)
		 RETURNING id, customer_id, status, created_at, updated_at`,
		customerID, models.OrderStatusPending,
	).Scan(&order.ID, &order.CustomerID, &order.Status, &order.CreatedAt, &order.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert order: %w", err)
	}

	for _, item := range items {
		var orderItem models.OrderItem
		err = tx.QueryRow(ctx,
			`INSERT INTO order_items (order_id, product_id, quantity) VALUES ($1, $2, $3)
			 RETURNING id, order_id, product_id, quantity`,
			order.ID, item.ProductID, item.Quantity,
		).Scan(&orderItem.ID, &orderItem.OrderID, &orderItem.ProductID, &orderItem.Quantity)
		if err != nil {
			return nil, fmt.Errorf("insert order item: %w", err)
		}
		order.Items = append(order.Items, orderItem)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit transaction: %w", err)
	}
	return &order, nil
}

func (p *Postgres) GetOrderByID(ctx context.Context, orderID, customerID int64) (*models.Order, error) {
	var order models.Order
	err := p.pool.QueryRow(ctx,
		`SELECT id, customer_id, status, created_at, updated_at
		 FROM orders WHERE id = $1 AND customer_id = $2`,
		orderID, customerID,
	).Scan(&order.ID, &order.CustomerID, &order.Status, &order.CreatedAt, &order.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrOrderNotFound
		}
		return nil, fmt.Errorf("get order: %w", err)
	}

	rows, err := p.pool.Query(ctx,
		`SELECT id, order_id, product_id, quantity FROM order_items WHERE order_id = $1`,
		orderID,
	)
	if err != nil {
		return nil, fmt.Errorf("get order items: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item models.OrderItem
		if err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.Quantity); err != nil {
			return nil, fmt.Errorf("scan order item: %w", err)
		}
		order.Items = append(order.Items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate order items: %w", err)
	}

	return &order, nil
}

func (p *Postgres) ListOrdersByCustomer(ctx context.Context, customerID int64) ([]models.Order, error) {
	rows, err := p.pool.Query(ctx,
		`SELECT id, customer_id, status, created_at, updated_at
		 FROM orders WHERE customer_id = $1 ORDER BY created_at DESC`,
		customerID,
	)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}
	defer rows.Close()

	var orders []models.Order
	for rows.Next() {
		var order models.Order
		if err := rows.Scan(&order.ID, &order.CustomerID, &order.Status, &order.CreatedAt, &order.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan order: %w", err)
		}
		orders = append(orders, order)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate orders: %w", err)
	}
	return orders, nil
}

func (p *Postgres) UpdateOrderStatus(ctx context.Context, orderID int64, status string) error {
	tag, err := p.pool.Exec(ctx,
		`UPDATE orders SET status = $1, updated_at = NOW()
		 WHERE id = $2 AND status = $3`,
		status, orderID, models.OrderStatusPending,
	)
	if err != nil {
		return fmt.Errorf("update order status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrOrderNotFound
	}
	return nil
}
