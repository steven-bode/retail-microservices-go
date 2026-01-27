package domain

import (
	"context"

	"github.com/google/uuid"
)

// ProductSnapshotRepository verwaltet das Read Model für Produkte
// Port für Hexagonal Architecture
type ProductSnapshotRepository interface {
	// Save speichert oder aktualisiert ein Product Snapshot
	Save(ctx context.Context, snapshot *ProductSnapshot) error

	// FindByID findet ein Snapshot anhand der Product ID
	FindByID(ctx context.Context, productID uuid.UUID) (*ProductSnapshot, error)

	// FindBySKU findet ein Snapshot anhand der SKU
	FindBySKU(ctx context.Context, sku string) (*ProductSnapshot, error)

	// Delete löscht ein Snapshot (falls Produkt gelöscht wurde)
	Delete(ctx context.Context, productID uuid.UUID) error
}

// PriceRuleRepository verwaltet Preisregeln
type PriceRuleRepository interface {
	// Save speichert oder aktualisiert eine Preisregel
	Save(ctx context.Context, rule *PriceRule) error

	// FindByID findet eine Regel anhand der ID
	FindByID(ctx context.Context, id uuid.UUID) (*PriceRule, error)

	// FindApplicableRules findet alle aktiven Regeln für ein Tier
	FindApplicableRules(ctx context.Context, tier CustomerTier) ([]*PriceRule, error)

	// List listet alle Regeln mit Pagination
	List(ctx context.Context, limit, offset int) ([]*PriceRule, error)
}

// InboxRepository verwaltet verarbeitete Events für Idempotenz
type InboxRepository interface {
	// Exists prüft ob ein Event bereits verarbeitet wurde
	Exists(ctx context.Context, eventID uuid.UUID) (bool, error)

	// Save speichert ein verarbeitetes Event
	Save(ctx context.Context, eventID uuid.UUID, eventType string, payload []byte) error
}

// EventConsumer definiert die Schnittstelle für Event Consumption
type EventConsumer interface {
	// Subscribe abonniert einen Event-Stream
	Subscribe(ctx context.Context, handler EventHandler) error

	// Close schließt die Verbindung
	Close() error
}

// EventHandler verarbeitet eingehende Events
type EventHandler interface {
	// Handle verarbeitet ein Event idempotent
	Handle(ctx context.Context, event *ConsumedEvent) error
}

type ConsumedEvent struct {
	ID            uuid.UUID
	Type          string
	AggregateID   uuid.UUID
	AggregateType string
	Payload       []byte
	OccurredAt    string
	CorrelationID string
}
