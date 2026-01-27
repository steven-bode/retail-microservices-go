package domain

import (
	"context"

	"github.com/google/uuid"
)

// ProductRepository definiert die Persistence-Schnittstelle
// Port für Hexagonal Architecture - wird von Adapters implementiert
type ProductRepository interface {
	// Save speichert ein Produkt (Create oder Update)
	Save(ctx context.Context, product *Product) error

	// FindByID findet ein Produkt anhand der ID
	FindByID(ctx context.Context, id uuid.UUID) (*Product, error)

	// FindBySKU findet ein Produkt anhand der SKU
	FindBySKU(ctx context.Context, sku string) (*Product, error)

	// ExistsBySKU prüft ob ein Produkt mit dieser SKU existiert
	ExistsBySKU(ctx context.Context, sku string) (bool, error)

	// List listet alle Produkte mit Pagination
	List(ctx context.Context, limit, offset int) ([]*Product, error)
}

// EventPublisher definiert die Event Publishing-Schnittstelle
// Port für Message Broker - wird von Outbox Adapter implementiert
type EventPublisher interface {
	// Publish publiziert ein Domain Event
	// Wichtig: Muss transactional mit Business Operation sein (Outbox Pattern)
	Publish(ctx context.Context, event DomainEvent) error

	// PublishBatch publiziert mehrere Events in einem Batch
	PublishBatch(ctx context.Context, events []DomainEvent) error
}
