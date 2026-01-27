package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type Product struct {
	ID           uuid.UUID
	SKU          string
	Name         string
	Description  string
	Category     string
	Availability Availability
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Availability struct {
	InStock       bool
	Quantity      int
	ReservedQty   int
	WarehouseCode string
	LastChecked   time.Time
}

// Domain errors
var (
	ErrInvalidSKU        = errors.New("SKU darf nicht leer sein")
	ErrInvalidName       = errors.New("Produktname darf nicht leer sein")
	ErrInvalidCategory   = errors.New("Kategorie darf nicht leer sein")
	ErrNegativeQuantity  = errors.New("Menge darf nicht negativ sein")
	ErrInsufficientStock = errors.New("nicht genügend Lagerbestand")
	ErrProductNotFound   = errors.New("Produkt nicht gefunden")
)

func NewProduct(sku, name, description, category string) (*Product, error) {
	if err := validateProductData(sku, name, category); err != nil {
		return nil, err
	}

	return &Product{
		ID:          uuid.New(),
		SKU:         sku,
		Name:        name,
		Description: description,
		Category:    category,
		Availability: Availability{
			InStock:     false,
			Quantity:    0,
			ReservedQty: 0,
			LastChecked: time.Now(),
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}, nil
}

func (p *Product) UpdateAvailability(quantity int, warehouseCode string) error {
	if quantity < 0 {
		return ErrNegativeQuantity
	}

	inStock := quantity > 0

	p.Availability = Availability{
		InStock:       inStock,
		Quantity:      quantity,
		ReservedQty:   p.Availability.ReservedQty,
		WarehouseCode: warehouseCode,
		LastChecked:   time.Now(),
	}
	p.UpdatedAt = time.Now()

	return nil
}

func (p *Product) ReserveStock(quantity int) error {
	if quantity < 0 {
		return ErrNegativeQuantity
	}

	availableQty := p.Availability.Quantity - p.Availability.ReservedQty
	if availableQty < quantity {
		return ErrInsufficientStock
	}

	p.Availability.ReservedQty += quantity
	p.UpdatedAt = time.Now()

	return nil
}

func (p *Product) ReleaseStock(quantity int) error {
	if quantity < 0 {
		return ErrNegativeQuantity
	}

	if p.Availability.ReservedQty < quantity {
		return errors.New("cannot release more than reserved")
	}

	p.Availability.ReservedQty -= quantity
	p.UpdatedAt = time.Now()

	return nil
}

func (p *Product) AvailableQuantity() int {
	return p.Availability.Quantity - p.Availability.ReservedQty
}

func (p *Product) IsAvailable() bool {
	return p.Availability.InStock && p.AvailableQuantity() > 0
}

func validateProductData(sku, name, category string) error {
	if sku == "" {
		return ErrInvalidSKU
	}
	if name == "" {
		return ErrInvalidName
	}
	if category == "" {
		return ErrInvalidCategory
	}
	return nil
}
