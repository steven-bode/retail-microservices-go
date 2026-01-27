package app

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/stevenbode/softserve/internal/platform/observability"
	"github.com/stevenbode/softserve/internal/pricing/domain"
)

// CalculatePriceQuery ist der Input für CalculatePrice Use Case
type CalculatePriceQuery struct {
	ProductID    uuid.UUID
	CustomerTier domain.CustomerTier
}

// CalculatePriceUseCase berechnet den Preis für einen Kunden
type CalculatePriceUseCase struct {
	snapshotRepo domain.ProductSnapshotRepository
	ruleRepo     domain.PriceRuleRepository
	logger       observability.Logger
}

func NewCalculatePriceUseCase(
	snapshotRepo domain.ProductSnapshotRepository,
	ruleRepo domain.PriceRuleRepository,
	logger observability.Logger,
) *CalculatePriceUseCase {
	return &CalculatePriceUseCase{
		snapshotRepo: snapshotRepo,
		ruleRepo:     ruleRepo,
		logger:       logger.With(observability.String("use_case", "calculate_price")),
	}
}

// Execute führt den Use Case aus
func (uc *CalculatePriceUseCase) Execute(ctx context.Context, query CalculatePriceQuery) (*domain.PriceQuote, error) {
	uc.logger.Info("calculating price",
		observability.UUID("product_id", query.ProductID),
		observability.String("customer_tier", string(query.CustomerTier)),
	)

	// Load Product Snapshot
	snapshot, err := uc.snapshotRepo.FindByID(ctx, query.ProductID)
	if err != nil {
		uc.logger.Error("failed to load product snapshot", err,
			observability.UUID("product_id", query.ProductID),
		)
		return nil, fmt.Errorf("failed to load product: %w", err)
	}

	// Check if product is available
	if !snapshot.InStock {
		uc.logger.Warn("product not available",
			observability.UUID("product_id", query.ProductID),
		)
		return nil, domain.ErrProductNotAvailable
	}

	// Load applicable Price Rules
	rules, err := uc.ruleRepo.FindApplicableRules(ctx, query.CustomerTier)
	if err != nil {
		uc.logger.Error("failed to load price rules", err,
			observability.String("customer_tier", string(query.CustomerTier)),
		)
		return nil, fmt.Errorf("failed to load price rules: %w", err)
	}

	uc.logger.Debug("loaded price rules",
		observability.Int("rule_count", len(rules)),
	)

	// Calculate Price (Domain Logic)
	quote, err := domain.CalculatePrice(snapshot, query.CustomerTier, rules, time.Now())
	if err != nil {
		uc.logger.Error("failed to calculate price", err,
			observability.UUID("product_id", query.ProductID),
		)
		return nil, fmt.Errorf("failed to calculate price: %w", err)
	}

	uc.logger.Info("price calculated successfully",
		observability.UUID("product_id", query.ProductID),
		observability.Int64("base_price", quote.BasePrice.Amount),
		observability.Int64("discounted_price", quote.DiscountedPrice.Amount),
		observability.String("discount_type", string(quote.Discount.Type)),
	)

	return quote, nil
}
