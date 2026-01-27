package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"

	"github.com/stevenbode/softserve/internal/platform/messaging"
	"github.com/stevenbode/softserve/internal/platform/observability"
	"github.com/stevenbode/softserve/internal/pricing/domain"
)

type NATSConsumer struct {
	subscriber messaging.Subscriber
	logger     observability.Logger
}

func NewNATSConsumer(
	nc *nats.Conn,
	logger observability.Logger,
) (domain.EventConsumer, error) {
	subscriber, err := messaging.NewNATSSubscriber(nc, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create NATS subscriber: %w", err)
	}

	return &NATSConsumer{
		subscriber: subscriber,
		logger:     logger.With(observability.String("component", "nats_consumer")),
	}, nil
}

// Subscribe abonniert einen Event-Stream
func (c *NATSConsumer) Subscribe(ctx context.Context, handler domain.EventHandler) error {
	subject := "catalog.events"
	consumerGroup := "pricing-service"

	c.logger.Info("subscribing to NATS subject",
		observability.String("subject", subject),
		observability.String("consumer_group", consumerGroup),
	)

	// Subscribe mit Handler-Wrapper
	err := c.subscriber.Subscribe(ctx, subject, consumerGroup, func(ctx context.Context, msg *messaging.Message) error {
		// Convert messaging.Message zu domain.ConsumedEvent
		event, err := c.convertMessage(msg)
		if err != nil {
			c.logger.Error("failed to convert message", err,
				observability.String("message_id", msg.ID),
			)
			return err
		}

		// Context mit Event ID anreichern
		ctx = observability.WithEventID(ctx, event.ID.String())

		// Call Domain Handler
		if err := handler.Handle(ctx, event); err != nil {
			c.logger.Error("handler failed", err,
				observability.UUID("event_id", event.ID),
				observability.String("event_type", event.Type),
			)
			return err
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("failed to subscribe: %w", err)
	}

	c.logger.Info("subscribed successfully",
		observability.String("subject", subject),
		observability.String("consumer_group", consumerGroup),
	)

	return nil
}

// Close schließt die Verbindung
func (c *NATSConsumer) Close() error {
	return c.subscriber.Close()
}

// convertMessage konvertiert NATS Message zu ConsumedEvent
func (c *NATSConsumer) convertMessage(msg *messaging.Message) (*domain.ConsumedEvent, error) {
	// Parse Event ID
	eventID, err := uuid.Parse(msg.ID)
	if err != nil {
		// Fallback: generiere neue ID
		eventID = uuid.New()
		c.logger.Warn("message has invalid ID, generating new one",
			observability.String("original_id", msg.ID),
			observability.UUID("new_id", eventID),
		)
	}

	// Parse Headers
	eventType := msg.Headers["event_type"]
	aggregateIDStr := msg.Headers["aggregate_id"]
	aggregateType := msg.Headers["aggregate_type"]

	aggregateID := uuid.Nil
	if aggregateIDStr != "" {
		if parsed, err := uuid.Parse(aggregateIDStr); err == nil {
			aggregateID = parsed
		}
	}

	var payload map[string]interface{}
	_ = json.Unmarshal(msg.Data, &payload)

	return &domain.ConsumedEvent{
		ID:            eventID,
		Type:          eventType,
		AggregateID:   aggregateID,
		AggregateType: aggregateType,
		Payload:       msg.Data,
		OccurredAt:    msg.Timestamp.Format(time.RFC3339),
		CorrelationID: msg.Headers["correlation_id"],
	}, nil
}
