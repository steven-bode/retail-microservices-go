package http

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/stevenbode/softserve/internal/platform/observability"
)

func NewRouter(
	handler *Handler,
	logger observability.Logger,
	metrics observability.MetricsCollector,
) http.Handler {
	r := mux.NewRouter()

	// Global Middleware (gilt für alle Routes)
	r.Use(RecoveryMiddleware(logger))
	r.Use(SecurityHeadersMiddleware())
	r.Use(RequestIDMiddleware(logger))
	r.Use(LoggingMiddleware(logger))
	r.Use(MetricsMiddleware(metrics))

	// Health Checks (ohne Auth)
	r.HandleFunc("/healthz", handler.Health).Methods(http.MethodGet)
	r.HandleFunc("/readyz", handler.Ready).Methods(http.MethodGet)

	// Metrics Endpoint (für Prometheus)
	r.Handle("/metrics", promhttp.Handler()).Methods(http.MethodGet)

	// API Routes v1
	api := r.PathPrefix("/v1").Subrouter()

	// TODO: Add Auth Middleware hier
	// api.Use(AuthMiddleware(authenticator))

	// Products Endpoints
	api.HandleFunc("/products", handler.CreateProduct).Methods(http.MethodPost)
	api.HandleFunc("/products/{id}", handler.GetProduct).Methods(http.MethodGet)
	api.HandleFunc("/products/{id}/availability", handler.UpdateAvailability).Methods(http.MethodPatch)

	return r
}
