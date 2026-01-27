package http

import (
	"time"

	"github.com/google/uuid"
)

type CreateProductRequest struct {
	SKU         string `json:"sku" validate:"required,min=3,max=100"`
	Name        string `json:"name" validate:"required,min=1,max=255"`
	Description string `json:"description" validate:"max=1000"`
	Category    string `json:"category" validate:"required,min=1,max=100"`
}

type UpdateAvailabilityRequest struct {
	Quantity      int    `json:"quantity" validate:"required,min=0"`
	WarehouseCode string `json:"warehouse_code" validate:"required,min=1,max=50"`
}

type ProductResponse struct {
	ID           uuid.UUID            `json:"id"`
	SKU          string               `json:"sku"`
	Name         string               `json:"name"`
	Description  string               `json:"description"`
	Category     string               `json:"category"`
	Availability AvailabilityResponse `json:"availability"`
	CreatedAt    time.Time            `json:"created_at"`
	UpdatedAt    time.Time            `json:"updated_at"`
}

type AvailabilityResponse struct {
	InStock       bool      `json:"in_stock"`
	Quantity      int       `json:"quantity"`
	Available     int       `json:"available"` // Quantity - ReservedQty
	WarehouseCode string    `json:"warehouse_code"`
	LastChecked   time.Time `json:"last_checked"`
}

type ErrorResponse struct {
	Error   string            `json:"error"`
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

type HealthResponse struct {
	Status  string            `json:"status"`
	Version string            `json:"version"`
	Checks  map[string]string `json:"checks,omitempty"`
}
