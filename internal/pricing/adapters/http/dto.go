package http

import (
	"time"

	"github.com/google/uuid"
)

type GetPriceRequest struct {
	ProductID    string `json:"product_id" validate:"required,uuid"`
	CustomerTier string `json:"customer_tier" validate:"required,oneof=standard silver gold platinum"`
}

type PriceQuoteResponse struct {
	ProductID       uuid.UUID        `json:"product_id"`
	SKU             string           `json:"sku"`
	BasePrice       MoneyResponse    `json:"base_price"`
	DiscountedPrice MoneyResponse    `json:"discounted_price"`
	Discount        DiscountResponse `json:"discount"`
	CustomerTier    string           `json:"customer_tier"`
	ValidUntil      time.Time        `json:"valid_until"`
	CalculatedAt    time.Time        `json:"calculated_at"`
}

type MoneyResponse struct {
	Amount    int64  `json:"amount"`
	Currency  string `json:"currency"`
	Formatted string `json:"formatted"`
}

type DiscountResponse struct {
	Type       string `json:"type"`
	Value      int64  `json:"value"`
	ReasonCode string `json:"reason_code"`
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
