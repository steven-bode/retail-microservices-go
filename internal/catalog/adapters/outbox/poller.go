package outbox

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenbode/softserve/internal/platform/messaging"
	"github.com/stevenbode/softserve/internal/platform/observability"
)

type Poller struct {
	pool      *pgxpool.Pool
	publisher messaging.Publisher
	logger    observability.Logger
	metrics   observability.MetricsCollector

	config PollerConfig
	stopCh chan struct{}
}

type PollerConfig struct {
	PollInterval time.Duration
	BatchSize    int
	MaxRetries   int
	Subject      string
}

func NewPoller(
	pool *pgxpool.Pool,
	publisher messaging.Publisher,
	logger observability.Logger,
	metrics observability.MetricsCollector,
	config PollerConfig,
) *Poller {
	return &Poller{
		pool:      pool,
		publisher: publisher,
		logger:    logger.With(observability.String("component", "outbox_poller")),
		metrics:   metrics,
		config:    config,
		stopCh:    make(chan struct{}),
	}
}

func (p *Poller) Start(ctx context.Context) error {
	p.logger.Info("starting outbox poller",
		observability.String("poll_interval", p.config.PollInterval.String()),
		observability.Int("batch_size", p.config.BatchSize),
	)

	ticker := time.NewTicker(p.config.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			p.logger.Info("outbox poller stopped")
			return ctx.Err()

		case <-p.stopCh:
			p.logger.Info("outbox poller stopped via stop signal")
			return nil

		case <-ticker.C:
			if err := p.pollAndPublish(ctx); err != nil {
				p.logger.Error("failed to poll and publish", err)
				// Continue polling auch bei Fehler
			}
		}
	}
}

// Stop stoppt den Poller gracefully
func (p *Poller) Stop() {
	close(p.stopCh)
}

func (p *Poller) pollAndPublish(ctx context.Context) error {
	startTime := time.Now()

	events, err := p.fetchUnpublishedEvents(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch unpublished events: %w", err)
	}

	if len(events) == 0 {
		p.metrics.RecordOutboxBacklog(0)
		return nil
	}

	p.logger.Debug("fetched unpublished events",
		observability.Int("count", len(events)),
	)

	p.metrics.RecordOutboxBacklog(len(events))

	published := 0
	for _, event := range events {
		if err := p.publishEvent(ctx, event); err != nil {
			p.logger.Error("failed to publish event", err,
				observability.UUID("event_id", event.ID),
				observability.String("event_type", event.EventType),
			)

			if err := p.incrementRetryCount(ctx, event.ID); err != nil {
				p.logger.Error("failed to increment retry count", err)
			}

			if event.RetryCount+1 >= p.config.MaxRetries {
				p.logger.Warn("event exceeded max retries, moving to manual intervention",
					observability.UUID("event_id", event.ID),
					observability.Int("retry_count", event.RetryCount+1),
				)
			}

			continue
		}

		if err := p.markAsPublished(ctx, event.ID); err != nil {
			p.logger.Error("failed to mark event as published", err,
				observability.UUID("event_id", event.ID),
			)
			continue
		}

		published++
	}

	duration := time.Since(startTime)
	p.logger.Info("poll cycle completed",
		observability.Int("fetched", len(events)),
		observability.Int("published", published),
		observability.String("duration", duration.String()),
	)

	p.metrics.RecordEventPublished("outbox_batch", duration)

	return nil
}

func (p *Poller) fetchUnpublishedEvents(ctx context.Context) ([]OutboxEvent, error) {
	query := `
		SELECT id, event_type, aggregate_id, aggregate_type, payload, retry_count
		FROM outbox_events
		WHERE published = FALSE
		ORDER BY created_at ASC
		LIMIT $1
	`

	rows, err := p.pool.Query(ctx, query, p.config.BatchSize)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []OutboxEvent
	for rows.Next() {
		var event OutboxEvent
		err := rows.Scan(
			&event.ID,
			&event.EventType,
			&event.AggregateID,
			&event.AggregateType,
			&event.Payload,
			&event.RetryCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan event: %w", err)
		}
		events = append(events, event)
	}

	return events, rows.Err()
}

func (p *Poller) publishEvent(ctx context.Context, event OutboxEvent) error {
	subject := p.config.Subject

	err := p.publisher.Publish(ctx, subject, event.Payload,
		messaging.WithMessageID(event.ID),
		messaging.WithHeaders(map[string]string{
			"event_type":     event.EventType,
			"aggregate_id":   event.AggregateID.String(),
			"aggregate_type": event.AggregateType,
		}),
	)

	if err != nil {
		p.metrics.RecordEventError(event.EventType, "publish_failed")
		return fmt.Errorf("failed to publish to NATS: %w", err)
	}

	p.logger.Debug("event published to NATS",
		observability.UUID("event_id", event.ID),
		observability.String("event_type", event.EventType),
		observability.String("subject", subject),
	)

	return nil
}

func (p *Poller) markAsPublished(ctx context.Context, eventID uuid.UUID) error {
	query := `
		UPDATE outbox_events
		SET published = TRUE, published_at = NOW()
		WHERE id = $1
	`

	_, err := p.pool.Exec(ctx, query, eventID)
	return err
}

func (p *Poller) incrementRetryCount(ctx context.Context, eventID uuid.UUID) error {
	query := `
		UPDATE outbox_events
		SET retry_count = retry_count + 1
		WHERE id = $1
	`

	_, err := p.pool.Exec(ctx, query, eventID)
	return err
}
