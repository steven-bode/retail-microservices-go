package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"

	"github.com/stevenbode/softserve/internal/catalog/app"
	"github.com/stevenbode/softserve/internal/catalog/domain"
	"github.com/stevenbode/softserve/internal/platform/observability"
	"github.com/stevenbode/softserve/internal/platform/security"
)

type Handler struct {
	createProduct      *app.CreateProductUseCase
	updateAvailability *app.UpdateAvailabilityUseCase
	getProduct         *app.GetProductUseCase
	validator          security.Validator
	logger             observability.Logger
	metrics            observability.MetricsCollector
}

func NewHandler(
	createProduct *app.CreateProductUseCase,
	updateAvailability *app.UpdateAvailabilityUseCase,
	getProduct *app.GetProductUseCase,
	validator security.Validator,
	logger observability.Logger,
	metrics observability.MetricsCollector,
) *Handler {
	return &Handler{
		createProduct:      createProduct,
		updateAvailability: updateAvailability,
		getProduct:         getProduct,
		validator:          validator,
		logger:             logger.With(observability.String("component", "http_handler")),
		metrics:            metrics,
	}
}

func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Warn("invalid request body", observability.Err(err))
		h.respondError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	// Validate Request
	if err := h.validator.Validate(req); err != nil {
		h.logger.Warn("validation failed", observability.Err(err))
		h.respondError(w, http.StatusBadRequest, "validation failed", parseValidationErrors(err))
		return
	}

	cmd := app.CreateProductCommand{
		SKU:         req.SKU,
		Name:        req.Name,
		Description: req.Description,
		Category:    req.Category,
	}

	product, err := h.createProduct.Execute(ctx, cmd)
	if err != nil {
		h.logger.Error("failed to create product", err)

		if errors.Is(err, domain.ErrInvalidSKU) || errors.Is(err, domain.ErrInvalidName) {
			h.respondError(w, http.StatusBadRequest, err.Error(), nil)
			return
		}

		h.respondError(w, http.StatusInternalServerError, "failed to create product", nil)
		return
	}

	// Response
	resp := mapProductToResponse(product)
	h.respondJSON(w, http.StatusCreated, resp)
}

func (h *Handler) GetProduct(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse Path Parameter
	vars := mux.Vars(r)
	productIDStr := vars["id"]

	productID, err := uuid.Parse(productIDStr)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid product ID", nil)
		return
	}

	query := app.GetProductQuery{ProductID: productID}
	product, err := h.getProduct.Execute(ctx, query)
	if err != nil {
		if errors.Is(err, domain.ErrProductNotFound) {
			h.respondError(w, http.StatusNotFound, "product not found", nil)
			return
		}

		h.logger.Error("failed to get product", err)
		h.respondError(w, http.StatusInternalServerError, "failed to retrieve product", nil)
		return
	}

	resp := mapProductToResponse(product)
	h.respondJSON(w, http.StatusOK, resp)
}

func (h *Handler) UpdateAvailability(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse Path Parameter
	vars := mux.Vars(r)
	productIDStr := vars["id"]

	productID, err := uuid.Parse(productIDStr)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid product ID", nil)
		return
	}

	var req UpdateAvailabilityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	// Validate Request
	if err := h.validator.Validate(req); err != nil {
		h.respondError(w, http.StatusBadRequest, "validation failed", parseValidationErrors(err))
		return
	}

	cmd := app.UpdateAvailabilityCommand{
		ProductID:     productID,
		Quantity:      req.Quantity,
		WarehouseCode: req.WarehouseCode,
	}

	product, err := h.updateAvailability.Execute(ctx, cmd)
	if err != nil {
		if errors.Is(err, domain.ErrProductNotFound) {
			h.respondError(w, http.StatusNotFound, "product not found", nil)
			return
		}

		if errors.Is(err, domain.ErrNegativeQuantity) {
			h.respondError(w, http.StatusBadRequest, err.Error(), nil)
			return
		}

		h.logger.Error("failed to update availability", err)
		h.respondError(w, http.StatusInternalServerError, "failed to update availability", nil)
		return
	}

	resp := mapProductToResponse(product)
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

func mapProductToResponse(product *domain.Product) ProductResponse {
	return ProductResponse{
		ID:          product.ID,
		SKU:         product.SKU,
		Name:        product.Name,
		Description: product.Description,
		Category:    product.Category,
		Availability: AvailabilityResponse{
			InStock:       product.Availability.InStock,
			Quantity:      product.Availability.Quantity,
			Available:     product.AvailableQuantity(),
			WarehouseCode: product.Availability.WarehouseCode,
			LastChecked:   product.Availability.LastChecked,
		},
		CreatedAt: product.CreatedAt,
		UpdatedAt: product.UpdatedAt,
	}
}

func parseValidationErrors(err error) map[string]string {
	return map[string]string{
		"validation": err.Error(),
	}
}
