package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenbode/softserve/internal/platform/observability"
	"github.com/stevenbode/softserve/internal/pricing/domain"
)

// ProductSnapshotRepository ist die PostgreSQL-Implementierung
type ProductSnapshotRepository struct {
	pool   *pgxpool.Pool
	logger observability.Logger
}

func NewProductSnapshotRepository(pool *pgxpool.Pool, logger observability.Logger) *ProductSnapshotRepository {
	return &ProductSnapshotRepository{
		pool:   pool,
		logger: logger.With(observability.String("component", "product_snapshot_repository")),
	}
}

// Save speichert oder aktualisiert ein Product Snapshot
func (r *ProductSnapshotRepository) Save(ctx context.Context, snapshot *domain.ProductSnapshot) error {
	query := `
		INSERT INTO product_snapshots (
			product_id, sku, name, category,
			base_price_amount, base_price_currency,
			in_stock, last_updated, created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, NOW()
		)
		ON CONFLICT (product_id) DO UPDATE SET
			sku = EXCLUDED.sku,
			name = EXCLUDED.name,
			category = EXCLUDED.category,
			base_price_amount = EXCLUDED.base_price_amount,
			base_price_currency = EXCLUDED.base_price_currency,
			in_stock = EXCLUDED.in_stock,
			last_updated = EXCLUDED.last_updated
	`

	_, err := r.pool.Exec(ctx, query,
		snapshot.ProductID,
		snapshot.SKU,
		snapshot.Name,
		snapshot.Category,
		snapshot.BasePrice.Amount,
		snapshot.BasePrice.Currency,
		snapshot.InStock,
		snapshot.LastUpdated,
	)

	if err != nil {
		r.logger.Error("failed to save product snapshot", err,
			observability.UUID("product_id", snapshot.ProductID),
			observability.String("sku", snapshot.SKU),
		)
		return fmt.Errorf("failed to save product snapshot: %w", err)
	}

	r.logger.Debug("product snapshot saved",
		observability.UUID("product_id", snapshot.ProductID),
		observability.String("sku", snapshot.SKU),
	)

	return nil
}

// FindByID findet ein Snapshot anhand der Product ID
func (r *ProductSnapshotRepository) FindByID(ctx context.Context, productID uuid.UUID) (*domain.ProductSnapshot, error) {
	query := `
		SELECT 
			product_id, sku, name, category,
			base_price_amount, base_price_currency,
			in_stock, last_updated
		FROM product_snapshots
		WHERE product_id = $1
	`

	var snapshot domain.ProductSnapshot
	var priceAmount int64
	var priceCurrency string

	err := r.pool.QueryRow(ctx, query, productID).Scan(
		&snapshot.ProductID,
		&snapshot.SKU,
		&snapshot.Name,
		&snapshot.Category,
		&priceAmount,
		&priceCurrency,
		&snapshot.InStock,
		&snapshot.LastUpdated,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrProductNotAvailable
		}
		r.logger.Error("failed to find product snapshot", err,
			observability.UUID("product_id", productID),
		)
		return nil, fmt.Errorf("failed to find product snapshot: %w", err)
	}

	// Reconstruct Money
	snapshot.BasePrice, _ = domain.NewMoney(priceAmount, priceCurrency)

	return &snapshot, nil
}

// FindBySKU findet ein Snapshot anhand der SKU
func (r *ProductSnapshotRepository) FindBySKU(ctx context.Context, sku string) (*domain.ProductSnapshot, error) {
	query := `
		SELECT 
			product_id, sku, name, category,
			base_price_amount, base_price_currency,
			in_stock, last_updated
		FROM product_snapshots
		WHERE sku = $1
	`

	var snapshot domain.ProductSnapshot
	var priceAmount int64
	var priceCurrency string

	err := r.pool.QueryRow(ctx, query, sku).Scan(
		&snapshot.ProductID,
		&snapshot.SKU,
		&snapshot.Name,
		&snapshot.Category,
		&priceAmount,
		&priceCurrency,
		&snapshot.InStock,
		&snapshot.LastUpdated,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrProductNotAvailable
		}
		r.logger.Error("failed to find product snapshot by SKU", err,
			observability.String("sku", sku),
		)
		return nil, fmt.Errorf("failed to find product snapshot: %w", err)
	}

	snapshot.BasePrice, _ = domain.NewMoney(priceAmount, priceCurrency)

	return &snapshot, nil
}

// Delete löscht ein Snapshot
func (r *ProductSnapshotRepository) Delete(ctx context.Context, productID uuid.UUID) error {
	query := `DELETE FROM product_snapshots WHERE product_id = $1`

	_, err := r.pool.Exec(ctx, query, productID)
	if err != nil {
		r.logger.Error("failed to delete product snapshot", err,
			observability.UUID("product_id", productID),
		)
		return fmt.Errorf("failed to delete product snapshot: %w", err)
	}

	return nil
}
