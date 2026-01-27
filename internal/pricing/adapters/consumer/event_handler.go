package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenbode/softserve/internal/platform/observability"
	"github.com/stevenbode/softserve/internal/pricing/adapters/postgres"
	"github.com/stevenbode/softserve/internal/pricing/domain"
)

// CatalogEventHandler verarbeitet Events aus catalog-service
type CatalogEventHandler struct {
	pool         *pgxpool.Pool
	snapshotRepo domain.ProductSnapshotRepository
	inboxRepo    *postgres.InboxRepository
	logger       observability.Logger
	metrics      observability.MetricsCollector
}

func NewCatalogEventHandler(
	pool *pgxpool.Pool,
	snapshotRepo domain.ProductSnapshotRepository,
	inboxRepo *postgres.InboxRepository,
	logger observability.Logger,
	metrics observability.MetricsCollector,
) *CatalogEventHandler {
	return &CatalogEventHandler{
		pool:         pool,
		snapshotRepo: snapshotRepo,
		inboxRepo:    inboxRepo,
		logger:       logger.With(observability.String("component", "catalog_event_handler")),
		metrics:      metrics,
	}
}

// Handle verarbeitet ein eingehendes Event idempotent
func (h *CatalogEventHandler) Handle(ctx context.Context, event *domain.ConsumedEvent) error {
	startTime := time.Now()

	h.logger.Info("processing catalog event",
		observability.UUID("event_id", event.ID),
		observability.String("event_type", event.Type),
		observability.UUID("aggregate_id", event.AggregateID),
	)

	// Idempotency Check
	exists, err := h.inboxRepo.Exists(ctx, event.ID)
	if err != nil {
		return fmt.Errorf("failed to check inbox: %w", err)
	}

	if exists {
		h.logger.Info("event already processed (idempotent skip)",
			observability.UUID("event_id", event.ID),
		)
		h.metrics.RecordEventConsumed(event.Type, time.Since(startTime))
		return nil
	}

	tx, err := h.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil {
			h.logger.Error("failed to rollback transaction", err)
		}
	}()

	// Route Event
	switch event.Type {
	case "catalog.product.created.v1":
		if err := h.handleProductCreated(ctx, event); err != nil {
			h.metrics.RecordEventError(event.Type, "processing_failed")
			return err
		}

	case "catalog.product.availability_updated.v1":
		if err := h.handleAvailabilityUpdated(ctx, event); err != nil {
			h.metrics.RecordEventError(event.Type, "processing_failed")
			return err
		}

	default:
		h.logger.Warn("unknown event type, skipping",
			observability.String("event_type", event.Type),
		)
		// Store in Inbox auch bei unknown events (idempotency)
	}

	// Save to Inbox (innerhalb der Transaction)
	if err := h.inboxRepo.SaveWithTx(ctx, tx, event.ID, event.Type, event.Payload); err != nil {
		return fmt.Errorf("failed to save to inbox: %w", err)
	}

	// Commit Transaction
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	duration := time.Since(startTime)
	h.metrics.RecordEventConsumed(event.Type, duration)

	h.logger.Info("event processed successfully",
		observability.UUID("event_id", event.ID),
		observability.String("event_type", event.Type),
		observability.String("duration", duration.String()),
	)

	return nil
}

// handleProductCreated verarbeitet ProductCreated Events
func (h *CatalogEventHandler) handleProductCreated(ctx context.Context, event *domain.ConsumedEvent) error {
	// Parse Event Payload
	var payload struct {
		EventID       string `json:"event_id"`
		EventType     string `json:"event_type"`
		AggregateID   string `json:"aggregate_id"`
		AggregateType string `json:"aggregate_type"`
		OccurredAt    string `json:"occurred_at"`
		SKU           string `json:"sku"`
		Name          string `json:"name"`
		Description   string `json:"description"`
		Category      string `json:"category"`
	}

	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		return fmt.Errorf("failed to unmarshal ProductCreated event: %w", err)
	}

	productID, err := uuid.Parse(payload.AggregateID)
	if err != nil {
		return fmt.Errorf("invalid product ID: %w", err)
	}

	// Create Product Snapshot
	// Default Base Price: 10 EUR (1000 cents) - in Production käme das aus catalog oder separate Config
	basePrice, _ := domain.NewMoney(1000, "EUR")

	snapshot := &domain.ProductSnapshot{
		ProductID:   productID,
		SKU:         payload.SKU,
		Name:        payload.Name,
		Category:    payload.Category,
		BasePrice:   basePrice,
		InStock:     false, // Initially not in stock
		LastUpdated: time.Now(),
	}

	if err := h.snapshotRepo.Save(ctx, snapshot); err != nil {
		return fmt.Errorf("failed to save product snapshot: %w", err)
	}

	h.logger.Info("product snapshot created",
		observability.UUID("product_id", productID),
		observability.String("sku", payload.SKU),
	)

	return nil
}

// handleAvailabilityUpdated verarbeitet AvailabilityUpdated Events
func (h *CatalogEventHandler) handleAvailabilityUpdated(ctx context.Context, event *domain.ConsumedEvent) error {
	// Parse Event Payload
	var payload struct {
		EventID       string `json:"event_id"`
		EventType     string `json:"event_type"`
		AggregateID   string `json:"aggregate_id"`
		AggregateType string `json:"aggregate_type"`
		OccurredAt    string `json:"occurred_at"`
		SKU           string `json:"sku"`
		InStock       bool   `json:"in_stock"`
		Quantity      int    `json:"quantity"`
		WarehouseCode string `json:"warehouse_code"`
	}

	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		return fmt.Errorf("failed to unmarshal AvailabilityUpdated event: %w", err)
	}

	productID, err := uuid.Parse(payload.AggregateID)
	if err != nil {
		return fmt.Errorf("invalid product ID: %w", err)
	}

	// Load existing Snapshot
	snapshot, err := h.snapshotRepo.FindByID(ctx, productID)
	if err != nil {
		// Snapshot existiert nicht - könnte passieren wenn Events out-of-order ankommen
		h.logger.Warn("product snapshot not found for availability update",
			observability.UUID("product_id", productID),
			observability.String("sku", payload.SKU),
		)
		// Erstelle Snapshot mit minimalen Daten
		basePrice, _ := domain.NewMoney(1000, "EUR")
		snapshot = &domain.ProductSnapshot{
			ProductID:   productID,
			SKU:         payload.SKU,
			Name:        "Unknown", // Wird durch späteren ProductCreated Event überschrieben
			Category:    "Unknown",
			BasePrice:   basePrice,
			InStock:     payload.InStock,
			LastUpdated: time.Now(),
		}
	} else {
		// Update Availability
		snapshot.InStock = payload.InStock
		snapshot.LastUpdated = time.Now()
	}

	if err := h.snapshotRepo.Save(ctx, snapshot); err != nil {
		return fmt.Errorf("failed to update product snapshot: %w", err)
	}

	h.logger.Info("product availability updated",
		observability.UUID("product_id", productID),
		observability.String("sku", payload.SKU),
		observability.Bool("in_stock", payload.InStock),
	)

	return nil
}
