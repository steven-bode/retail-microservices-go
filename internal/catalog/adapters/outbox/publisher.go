package outbox

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenbode/softserve/internal/catalog/domain"
	"github.com/stevenbode/softserve/internal/platform/db"
	"github.com/stevenbode/softserve/internal/platform/observability"
)

// OutboxPublisher implementiert domain.EventPublisher via Outbox Pattern
// Events werden in die Outbox-Tabelle geschrieben statt direkt an NATS
type OutboxPublisher struct {
	pool   *pgxpool.Pool
	logger observability.Logger
}

func NewOutboxPublisher(pool *pgxpool.Pool, logger observability.Logger) *OutboxPublisher {
	return &OutboxPublisher{
		pool:   pool,
		logger: logger.With(observability.String("component", "outbox_publisher")),
	}
}

// Publish schreibt ein Event in die Outbox-Tabelle
// WICHTIG: Muss innerhalb der gleichen Transaktion wie die Business-Operation aufgerufen werden
func (p *OutboxPublisher) Publish(ctx context.Context, event domain.DomainEvent) error {
	return p.PublishBatch(ctx, []domain.DomainEvent{event})
}

// PublishBatch schreibt mehrere Events in die Outbox
func (p *OutboxPublisher) PublishBatch(ctx context.Context, events []domain.DomainEvent) error {
	if len(events) == 0 {
		return nil
	}

	// Serialisiere Events zu JSON
	for _, event := range events {
		payload, err := json.Marshal(event)
		if err != nil {
			p.logger.Error("failed to marshal event", err,
				observability.UUID("event_id", event.EventID()),
				observability.String("event_type", event.EventType()),
			)
			return fmt.Errorf("failed to marshal event: %w", err)
		}

		// Insert in Outbox (verwendet Connection aus Context falls in Transaction)
		query := `
			INSERT INTO outbox_events (
				id, event_type, aggregate_id, aggregate_type, payload, published, created_at
			) VALUES (
				$1, $2, $3, $4, $5, FALSE, NOW()
			)
		`

		var executor interface {
			Exec(ctx context.Context, sql string, arguments ...interface{}) error
		}

		// Versuche Transaction aus Context zu holen
		if tx := getTxFromContext(ctx); tx != nil {
			executor = tx
		} else {
			// Fallback: nutze Pool direkt (sollte in Production nicht passieren)
			executor = &poolExecutor{pool: p.pool}
		}

		err = executor.Exec(ctx, query,
			event.EventID(),
			event.EventType(),
			event.AggregateID(),
			event.AggregateType(),
			payload,
		)

		if err != nil {
			p.logger.Error("failed to insert event into outbox", err,
				observability.UUID("event_id", event.EventID()),
				observability.String("event_type", event.EventType()),
			)
			return fmt.Errorf("failed to insert into outbox: %w", err)
		}

		p.logger.Debug("event written to outbox",
			observability.UUID("event_id", event.EventID()),
			observability.String("event_type", event.EventType()),
			observability.UUID("aggregate_id", event.AggregateID()),
		)
	}

	return nil
}

// Helper um Transaction aus Context zu holen
type txContextKey struct{}

// WithTx fügt eine Transaction zum Context hinzu
func WithTx(ctx context.Context, tx db.Transaction) context.Context {
	return context.WithValue(ctx, txContextKey{}, tx)
}

// getTxFromContext holt die Transaction aus dem Context
func getTxFromContext(ctx context.Context) db.Transaction {
	if tx, ok := ctx.Value(txContextKey{}).(db.Transaction); ok {
		return tx
	}
	return nil
}

// poolExecutor ist ein Adapter um Pool.Exec zu wrappen
type poolExecutor struct {
	pool *pgxpool.Pool
}

func (e *poolExecutor) Exec(ctx context.Context, sql string, arguments ...interface{}) error {
	_, err := e.pool.Exec(ctx, sql, arguments...)
	return err
}

type OutboxEvent struct {
	ID            uuid.UUID
	EventType     string
	AggregateID   uuid.UUID
	AggregateType string
	Payload       []byte
	RetryCount    int
}
