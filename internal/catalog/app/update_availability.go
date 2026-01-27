package app

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/stevenbode/softserve/internal/catalog/domain"
	"github.com/stevenbode/softserve/internal/platform/db"
	"github.com/stevenbode/softserve/internal/platform/observability"
)

// UpdateAvailabilityCommand ist der Input für UpdateAvailability Use Case
type UpdateAvailabilityCommand struct {
	ProductID     uuid.UUID
	Quantity      int
	WarehouseCode string
}

// UpdateAvailabilityUseCase aktualisiert die Produktverfügbarkeit
type UpdateAvailabilityUseCase struct {
	repo      domain.ProductRepository
	publisher domain.EventPublisher
	txManager db.TransactionManager
	logger    observability.Logger
}

func NewUpdateAvailabilityUseCase(
	repo domain.ProductRepository,
	publisher domain.EventPublisher,
	txManager db.TransactionManager,
	logger observability.Logger,
) *UpdateAvailabilityUseCase {
	return &UpdateAvailabilityUseCase{
		repo:      repo,
		publisher: publisher,
		txManager: txManager,
		logger:    logger.With(observability.String("use_case", "update_availability")),
	}
}

// Execute führt den Use Case aus
func (uc *UpdateAvailabilityUseCase) Execute(ctx context.Context, cmd UpdateAvailabilityCommand) (*domain.Product, error) {
	correlationID := observability.GetRequestID(ctx)

	uc.logger.Info("updating product availability",
		observability.UUID("product_id", cmd.ProductID),
		observability.Int("quantity", cmd.Quantity),
		observability.String("correlation_id", correlationID),
	)

	// Lade Produkt
	product, err := uc.repo.FindByID(ctx, cmd.ProductID)
	if err != nil {
		uc.logger.Error("failed to find product", err,
			observability.UUID("product_id", cmd.ProductID),
		)
		return nil, fmt.Errorf("failed to find product: %w", err)
	}

	// Update Availability (Domain Logic)
	if err := product.UpdateAvailability(cmd.Quantity, cmd.WarehouseCode); err != nil {
		uc.logger.Error("failed to update availability", err,
			observability.UUID("product_id", cmd.ProductID),
		)
		return nil, fmt.Errorf("failed to update availability: %w", err)
	}

	// Erstelle Event
	event := domain.NewProductAvailabilityUpdatedEvent(product, correlationID)

	// Transactional: Save + Publish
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
		uc.logger.Error("failed to update availability", err,
			observability.UUID("product_id", cmd.ProductID),
		)
		return nil, err
	}

	uc.logger.Info("availability updated successfully",
		observability.UUID("product_id", cmd.ProductID),
		observability.Int("new_quantity", cmd.Quantity),
	)

	return product, nil
}
