package app

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/stevenbode/softserve/internal/catalog/domain"
	"github.com/stevenbode/softserve/internal/platform/observability"
)

// GetProductQuery ist der Input für GetProduct Use Case
type GetProductQuery struct {
	ProductID uuid.UUID
}

// GetProductUseCase holt ein Produkt anhand der ID
type GetProductUseCase struct {
	repo   domain.ProductRepository
	logger observability.Logger
}

func NewGetProductUseCase(
	repo domain.ProductRepository,
	logger observability.Logger,
) *GetProductUseCase {
	return &GetProductUseCase{
		repo:   repo,
		logger: logger.With(observability.String("use_case", "get_product")),
	}
}

// Execute führt den Use Case aus
func (uc *GetProductUseCase) Execute(ctx context.Context, query GetProductQuery) (*domain.Product, error) {
	uc.logger.Debug("fetching product",
		observability.UUID("product_id", query.ProductID),
	)

	product, err := uc.repo.FindByID(ctx, query.ProductID)
	if err != nil {
		uc.logger.Error("failed to fetch product", err,
			observability.UUID("product_id", query.ProductID),
		)
		return nil, fmt.Errorf("failed to fetch product: %w", err)
	}

	return product, nil
}
