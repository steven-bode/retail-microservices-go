package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenbode/softserve/internal/catalog/domain"
	"github.com/stevenbode/softserve/internal/platform/observability"
)

// ProductRepository ist die PostgreSQL-Implementierung des domain.ProductRepository
type ProductRepository struct {
	pool   *pgxpool.Pool
	logger observability.Logger
}

func NewProductRepository(pool *pgxpool.Pool, logger observability.Logger) *ProductRepository {
	return &ProductRepository{
		pool:   pool,
		logger: logger.With(observability.String("component", "product_repository")),
	}
}

// Save speichert oder aktualisiert ein Produkt
func (r *ProductRepository) Save(ctx context.Context, product *domain.Product) error {
	query := `
		INSERT INTO products (
			id, sku, name, description, category,
			in_stock, quantity, reserved_qty, warehouse_code, last_checked,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
		)
		ON CONFLICT (id) DO UPDATE SET
			sku = EXCLUDED.sku,
			name = EXCLUDED.name,
			description = EXCLUDED.description,
			category = EXCLUDED.category,
			in_stock = EXCLUDED.in_stock,
			quantity = EXCLUDED.quantity,
			reserved_qty = EXCLUDED.reserved_qty,
			warehouse_code = EXCLUDED.warehouse_code,
			last_checked = EXCLUDED.last_checked,
			updated_at = EXCLUDED.updated_at
	`

	_, err := r.pool.Exec(ctx, query,
		product.ID,
		product.SKU,
		product.Name,
		product.Description,
		product.Category,
		product.Availability.InStock,
		product.Availability.Quantity,
		product.Availability.ReservedQty,
		product.Availability.WarehouseCode,
		product.Availability.LastChecked,
		product.CreatedAt,
		product.UpdatedAt,
	)

	if err != nil {
		r.logger.Error("failed to save product", err,
			observability.UUID("product_id", product.ID),
			observability.String("sku", product.SKU),
		)
		return fmt.Errorf("failed to save product: %w", err)
	}

	r.logger.Debug("product saved",
		observability.UUID("product_id", product.ID),
		observability.String("sku", product.SKU),
	)

	return nil
}

// FindByID findet ein Produkt anhand der ID
func (r *ProductRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	query := `
		SELECT 
			id, sku, name, description, category,
			in_stock, quantity, reserved_qty, warehouse_code, last_checked,
			created_at, updated_at
		FROM products
		WHERE id = $1
	`

	var product domain.Product
	var availability domain.Availability

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&product.ID,
		&product.SKU,
		&product.Name,
		&product.Description,
		&product.Category,
		&availability.InStock,
		&availability.Quantity,
		&availability.ReservedQty,
		&availability.WarehouseCode,
		&availability.LastChecked,
		&product.CreatedAt,
		&product.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrProductNotFound
		}
		r.logger.Error("failed to find product by id", err,
			observability.UUID("product_id", id),
		)
		return nil, fmt.Errorf("failed to find product: %w", err)
	}

	product.Availability = availability

	return &product, nil
}

// FindBySKU findet ein Produkt anhand der SKU
func (r *ProductRepository) FindBySKU(ctx context.Context, sku string) (*domain.Product, error) {
	query := `
		SELECT 
			id, sku, name, description, category,
			in_stock, quantity, reserved_qty, warehouse_code, last_checked,
			created_at, updated_at
		FROM products
		WHERE sku = $1
	`

	var product domain.Product
	var availability domain.Availability

	err := r.pool.QueryRow(ctx, query, sku).Scan(
		&product.ID,
		&product.SKU,
		&product.Name,
		&product.Description,
		&product.Category,
		&availability.InStock,
		&availability.Quantity,
		&availability.ReservedQty,
		&availability.WarehouseCode,
		&availability.LastChecked,
		&product.CreatedAt,
		&product.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrProductNotFound
		}
		r.logger.Error("failed to find product by sku", err,
			observability.String("sku", sku),
		)
		return nil, fmt.Errorf("failed to find product: %w", err)
	}

	product.Availability = availability

	return &product, nil
}

// ExistsBySKU prüft ob ein Produkt mit dieser SKU existiert
func (r *ProductRepository) ExistsBySKU(ctx context.Context, sku string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM products WHERE sku = $1)`

	var exists bool
	err := r.pool.QueryRow(ctx, query, sku).Scan(&exists)
	if err != nil {
		r.logger.Error("failed to check product existence", err,
			observability.String("sku", sku),
		)
		return false, fmt.Errorf("failed to check product existence: %w", err)
	}

	return exists, nil
}

// List listet alle Produkte mit Pagination
func (r *ProductRepository) List(ctx context.Context, limit, offset int) ([]*domain.Product, error) {
	query := `
		SELECT 
			id, sku, name, description, category,
			in_stock, quantity, reserved_qty, warehouse_code, last_checked,
			created_at, updated_at
		FROM products
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		r.logger.Error("failed to list products", err,
			observability.Int("limit", limit),
			observability.Int("offset", offset),
		)
		return nil, fmt.Errorf("failed to list products: %w", err)
	}
	defer rows.Close()

	var products []*domain.Product
	for rows.Next() {
		var product domain.Product
		var availability domain.Availability

		err := rows.Scan(
			&product.ID,
			&product.SKU,
			&product.Name,
			&product.Description,
			&product.Category,
			&availability.InStock,
			&availability.Quantity,
			&availability.ReservedQty,
			&availability.WarehouseCode,
			&availability.LastChecked,
			&product.CreatedAt,
			&product.UpdatedAt,
		)
		if err != nil {
			r.logger.Error("failed to scan product row", err)
			return nil, fmt.Errorf("failed to scan product: %w", err)
		}

		product.Availability = availability
		products = append(products, &product)
	}

	if err := rows.Err(); err != nil {
		r.logger.Error("error iterating product rows", err)
		return nil, fmt.Errorf("error iterating products: %w", err)
	}

	return products, nil
}
