package domain

import (
	"time"

	"github.com/google/uuid"
)

// DomainEvent ist das Interface für alle Domain Events
type DomainEvent interface {
	EventID() uuid.UUID
	EventType() string
	AggregateID() uuid.UUID
	AggregateType() string
	OccurredAt() time.Time
}

// BaseEvent enthält gemeinsame Event-Felder
type BaseEvent struct {
	ID            uuid.UUID `json:"event_id"`
	Type          string    `json:"event_type"`
	AggID         uuid.UUID `json:"aggregate_id"`
	AggType       string    `json:"aggregate_type"`
	Timestamp     time.Time `json:"occurred_at"`
	CorrelationID string    `json:"correlation_id,omitempty"`
}

func (e BaseEvent) EventID() uuid.UUID     { return e.ID }
func (e BaseEvent) EventType() string      { return e.Type }
func (e BaseEvent) AggregateID() uuid.UUID { return e.AggID }
func (e BaseEvent) AggregateType() string  { return e.AggType }
func (e BaseEvent) OccurredAt() time.Time  { return e.Timestamp }

// Event Types
const (
	EventTypeProductCreated             = "catalog.product.created.v1"
	EventTypeProductAvailabilityUpdated = "catalog.product.availability_updated.v1"
)

type ProductCreatedEvent struct {
	BaseEvent
	SKU         string `json:"sku"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"`
}

func NewProductCreatedEvent(product *Product, correlationID string) *ProductCreatedEvent {
	return &ProductCreatedEvent{
		BaseEvent: BaseEvent{
			ID:            uuid.New(),
			Type:          EventTypeProductCreated,
			AggID:         product.ID,
			AggType:       "product",
			Timestamp:     time.Now(),
			CorrelationID: correlationID,
		},
		SKU:         product.SKU,
		Name:        product.Name,
		Description: product.Description,
		Category:    product.Category,
	}
}

type ProductAvailabilityUpdatedEvent struct {
	BaseEvent
	SKU           string `json:"sku"`
	InStock       bool   `json:"in_stock"`
	Quantity      int    `json:"quantity"`
	WarehouseCode string `json:"warehouse_code"`
}

func NewProductAvailabilityUpdatedEvent(product *Product, correlationID string) *ProductAvailabilityUpdatedEvent {
	return &ProductAvailabilityUpdatedEvent{
		BaseEvent: BaseEvent{
			ID:            uuid.New(),
			Type:          EventTypeProductAvailabilityUpdated,
			AggID:         product.ID,
			AggType:       "product",
			Timestamp:     time.Now(),
			CorrelationID: correlationID,
		},
		SKU:           product.SKU,
		InStock:       product.Availability.InStock,
		Quantity:      product.Availability.Quantity,
		WarehouseCode: product.Availability.WarehouseCode,
	}
}
