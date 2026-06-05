package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/ecommerce-store/internal/models"
	"github.com/jackc/pgx/v5"
)

var ErrProductNotFound = errors.New("product not found")

func (p *Postgres) ProductExists(ctx context.Context, productID int64) (bool, error) {
	var exists bool
	err := p.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM products WHERE id = $1)`,
		productID,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check product exists: %w", err)
	}
	return exists, nil
}

func (p *Postgres) GetProductByID(ctx context.Context, productID int64) (*models.Product, error) {
	var product models.Product
	err := p.pool.QueryRow(ctx,
		`SELECT id, name, price_cents FROM products WHERE id = $1`,
		productID,
	).Scan(&product.ID, &product.Name, &product.PriceCents)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProductNotFound
		}
		return nil, fmt.Errorf("get product: %w", err)
	}
	return &product, nil
}

func (p *Postgres) ListProducts(ctx context.Context) ([]models.Product, error) {
	rows, err := p.pool.Query(ctx,
		`SELECT id, name, price_cents FROM products ORDER BY id`,
	)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var product models.Product
		if err := rows.Scan(&product.ID, &product.Name, &product.PriceCents); err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}
		products = append(products, product)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate products: %w", err)
	}
	return products, nil
}
