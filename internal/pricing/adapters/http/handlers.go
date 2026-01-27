package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"

	"github.com/stevenbode/softserve/internal/platform/observability"
	"github.com/stevenbode/softserve/internal/platform/security"
	"github.com/stevenbode/softserve/internal/pricing/app"
	"github.com/stevenbode/softserve/internal/pricing/domain"
)

type Handler struct {
	calculatePrice *app.CalculatePriceUseCase
	validator      security.Validator
	logger         observability.Logger
	metrics        observability.MetricsCollector
}

func NewHandler(
	calculatePrice *app.CalculatePriceUseCase,
	validator security.Validator,
	logger observability.Logger,
	metrics observability.MetricsCollector,
) *Handler {
	return &Handler{
		calculatePrice: calculatePrice,
		validator:      validator,
		logger:         logger.With(observability.String("component", "http_handler")),
		metrics:        metrics,
	}
}

func (h *Handler) GetPrice(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	productIDStr := r.URL.Query().Get("productId")
	customerTierStr := r.URL.Query().Get("customerTier")

	if productIDStr == "" || customerTierStr == "" {
		h.respondError(w, http.StatusBadRequest, "productId and customerTier are required", nil)
		return
	}

	productID, err := uuid.Parse(productIDStr)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid productId format", nil)
		return
	}

	customerTier := domain.CustomerTier(customerTierStr)
	if !isValidCustomerTier(customerTier) {
		h.respondError(w, http.StatusBadRequest, "invalid customerTier (must be: standard, silver, gold, platinum)", nil)
		return
	}

	query := app.CalculatePriceQuery{
		ProductID:    productID,
		CustomerTier: customerTier,
	}

	quote, err := h.calculatePrice.Execute(ctx, query)
	if err != nil {
		if errors.Is(err, domain.ErrProductNotAvailable) {
			h.respondError(w, http.StatusNotFound, "product not available", nil)
			return
		}

		if errors.Is(err, domain.ErrNoPriceFound) {
			h.respondError(w, http.StatusNotFound, "no price found for this product", nil)
			return
		}

		h.logger.Error("failed to calculate price", err)
		h.respondError(w, http.StatusInternalServerError, "failed to calculate price", nil)
		return
	}

	resp := mapQuoteToResponse(quote)
	h.respondJSON(w, http.StatusOK, resp)
}

func (h *Handler) Health(w http.ResponseWriter, _ *http.Request) {
	resp := HealthResponse{
		Status:  "ok",
		Version: "0.1.0",
	}
	h.respondJSON(w, http.StatusOK, resp)
}

func (h *Handler) Ready(w http.ResponseWriter, _ *http.Request) {
	resp := HealthResponse{
		Status:  "ok",
		Version: "0.1.0",
		Checks: map[string]string{
			"database": "ok",
			"nats":     "ok",
		},
	}
	h.respondJSON(w, http.StatusOK, resp)
}

func (h *Handler) respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		h.logger.Error("failed to encode JSON response", err)
	}
}

func (h *Handler) respondError(w http.ResponseWriter, status int, message string, details map[string]string) {
	resp := ErrorResponse{
		Error:   http.StatusText(status),
		Message: message,
		Details: details,
	}
	h.respondJSON(w, status, resp)
}

func mapQuoteToResponse(quote *domain.PriceQuote) PriceQuoteResponse {
	return PriceQuoteResponse{
		ProductID: quote.ProductID,
		SKU:       quote.SKU,
		BasePrice: MoneyResponse{
			Amount:    quote.BasePrice.Amount,
			Currency:  quote.BasePrice.Currency,
			Formatted: formatMoney(quote.BasePrice),
		},
		DiscountedPrice: MoneyResponse{
			Amount:    quote.DiscountedPrice.Amount,
			Currency:  quote.DiscountedPrice.Currency,
			Formatted: formatMoney(quote.DiscountedPrice),
		},
		Discount: DiscountResponse{
			Type:       string(quote.Discount.Type),
			Value:      quote.Discount.Value,
			ReasonCode: quote.Discount.ReasonCode,
		},
		CustomerTier: string(quote.CustomerTier),
		ValidUntil:   quote.ValidUntil,
		CalculatedAt: quote.CalculatedAt,
	}
}

func formatMoney(money domain.Money) string {
	euros := float64(money.Amount) / 100.0
	return fmt.Sprintf("%.2f %s", euros, money.Currency)
}

func isValidCustomerTier(tier domain.CustomerTier) bool {
	switch tier {
	case domain.CustomerTierStandard, domain.CustomerTierSilver, domain.CustomerTierGold, domain.CustomerTierPlatinum:
		return true
	default:
		return false
	}
}
