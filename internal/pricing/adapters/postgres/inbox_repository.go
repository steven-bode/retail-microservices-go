package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenbode/softserve/internal/platform/observability"
)

// InboxRepository ist die PostgreSQL-Implementierung
type InboxRepository struct {
	pool   *pgxpool.Pool
	logger observability.Logger
}

func NewInboxRepository(pool *pgxpool.Pool, logger observability.Logger) *InboxRepository {
	return &InboxRepository{
		pool:   pool,
		logger: logger.With(observability.String("component", "inbox_repository")),
	}
}

// Exists prüft ob ein Event bereits verarbeitet wurde
func (r *InboxRepository) Exists(ctx context.Context, eventID uuid.UUID) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM inbox_events WHERE event_id = $1)`

	var exists bool
	err := r.pool.QueryRow(ctx, query, eventID).Scan(&exists)
	if err != nil {
		r.logger.Error("failed to check inbox existence", err,
			observability.UUID("event_id", eventID),
		)
		return false, fmt.Errorf("failed to check inbox: %w", err)
	}

	return exists, nil
}

// Save speichert ein verarbeitetes Event
// WICHTIG: Muss innerhalb der gleichen Transaktion wie die Business Logic aufgerufen werden
func (r *InboxRepository) Save(ctx context.Context, eventID uuid.UUID, eventType string, payload []byte) error {
	query := `
		INSERT INTO inbox_events (
			event_id, event_type, aggregate_id, aggregate_type, payload, processed_at
		) VALUES (
			$1, $2, $3, $4, $5, NOW()
		)
		ON CONFLICT (event_id) DO NOTHING
	`

	// Extract aggregate info from payload (simplified - in production parse JSON)
	aggregateID := uuid.Nil
	aggregateType := "unknown"

	_, err := r.pool.Exec(ctx, query,
		eventID,
		eventType,
		aggregateID,
		aggregateType,
		payload,
	)

	if err != nil {
		r.logger.Error("failed to save to inbox", err,
			observability.UUID("event_id", eventID),
			observability.String("event_type", eventType),
		)
		return fmt.Errorf("failed to save to inbox: %w", err)
	}

	r.logger.Debug("event saved to inbox",
		observability.UUID("event_id", eventID),
		observability.String("event_type", eventType),
	)

	return nil
}

// SaveWithTx speichert ein Event innerhalb einer Transaction
func (r *InboxRepository) SaveWithTx(ctx context.Context, tx pgx.Tx, eventID uuid.UUID, eventType string, payload []byte) error {
	query := `
		INSERT INTO inbox_events (
			event_id, event_type, aggregate_id, aggregate_type, payload, processed_at
		) VALUES (
			$1, $2, $3, $4, $5, NOW()
		)
		ON CONFLICT (event_id) DO NOTHING
	`

	aggregateID := uuid.Nil
	aggregateType := "unknown"

	_, err := tx.Exec(ctx, query,
		eventID,
		eventType,
		aggregateID,
		aggregateType,
		payload,
	)

	if err != nil {
		return fmt.Errorf("failed to save to inbox: %w", err)
	}

	return nil
}
