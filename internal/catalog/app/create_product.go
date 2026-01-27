package app

import (
	"context"
	"fmt"

	"github.com/stevenbode/softserve/internal/catalog/domain"
	"github.com/stevenbode/softserve/internal/platform/db"
	"github.com/stevenbode/softserve/internal/platform/observability"
)

type CreateProductCommand struct {
	SKU         string
	Name        string
	Description string
	Category    string
}

type CreateProductUseCase struct {
	repo      domain.ProductRepository
	publisher domain.EventPublisher
	txManager db.TransactionManager
	logger    observability.Logger
}

func NewCreateProductUseCase(
	repo domain.ProductRepository,
	publisher domain.EventPublisher,
	txManager db.TransactionManager,
	logger observability.Logger,
) *CreateProductUseCase {
	return &CreateProductUseCase{
		repo:      repo,
		publisher: publisher,
		txManager: txManager,
		logger:    logger.With(observability.String("use_case", "create_product")),
	}
}

func (uc *CreateProductUseCase) Execute(ctx context.Context, cmd CreateProductCommand) (*domain.Product, error) {
	correlationID := observability.GetRequestID(ctx)

	uc.logger.Info("creating product",
		observability.String("sku", cmd.SKU),
		observability.String("correlation_id", correlationID),
	)

	exists, err := uc.repo.ExistsBySKU(ctx, cmd.SKU)
	if err != nil {
		return nil, fmt.Errorf("failed to check SKU existence: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("product with SKU %s already exists", cmd.SKU)
	}

	product, err := domain.NewProduct(cmd.SKU, cmd.Name, cmd.Description, cmd.Category)
	if err != nil {
		uc.logger.Error("failed to create product entity", err,
			observability.String("sku", cmd.SKU),
		)
		return nil, fmt.Errorf("invalid product data: %w", err)
	}

	event := domain.NewProductCreatedEvent(product, correlationID)

	err = uc.txManager.WithTransaction(ctx, func(ctx context.Context, _ db.Transaction) error {
		if err := uc.repo.Save(ctx, product); err != nil {
			return fmt.Errorf("failed to save product: %w", err)
		}

		if err := uc.publisher.Publish(ctx, event); err != nil {
			return fmt.Errorf("failed to publish event: %w", err)
		}

		return nil
	})

	if err != nil {
		uc.logger.Error("failed to create product", err,
			observability.String("sku", cmd.SKU),
		)
		return nil, err
	}

	uc.logger.Info("product created successfully",
		observability.UUID("product_id", product.ID),
		observability.String("sku", cmd.SKU),
	)

	return product, nil
}
