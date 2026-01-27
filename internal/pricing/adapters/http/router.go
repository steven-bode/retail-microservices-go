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

	// Global Middleware
	r.Use(RecoveryMiddleware(logger))
	r.Use(SecurityHeadersMiddleware())
	r.Use(RequestIDMiddleware(logger))
	r.Use(LoggingMiddleware(logger))
	r.Use(MetricsMiddleware(metrics))

	// Health Checks
	r.HandleFunc("/healthz", handler.Health).Methods(http.MethodGet)
	r.HandleFunc("/readyz", handler.Ready).Methods(http.MethodGet)

	// Metrics Endpoint
	r.Handle("/metrics", promhttp.Handler()).Methods(http.MethodGet)

	// API Routes v1
	api := r.PathPrefix("/v1").Subrouter()

	// Pricing Endpoints
	api.HandleFunc("/prices", handler.GetPrice).Methods(http.MethodGet)

	return r
}

// Middleware (kopiert von catalog-service - könnte in shared package verschoben werden)

func RequestIDMiddleware(_ observability.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestID := r.Header.Get("X-Request-ID")
			if requestID == "" {
				requestID = generateRequestID()
			}
			ctx := observability.WithRequestID(r.Context(), requestID)
			w.Header().Set("X-Request-ID", requestID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func LoggingMiddleware(logger observability.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			logger.Info("incoming request",
				observability.String("method", r.Method),
				observability.String("path", r.URL.Path),
				observability.String("request_id", observability.GetRequestID(r.Context())),
			)
			next.ServeHTTP(w, r)
		})
	}
}

func MetricsMiddleware(_ observability.MetricsCollector) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = r
			next.ServeHTTP(w, r)
		})
	}
}

func RecoveryMiddleware(logger observability.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					logger.Error("panic recovered", nil, observability.Any("panic", err))
					w.WriteHeader(http.StatusInternalServerError)
				}
			}()
			_ = r
			next.ServeHTTP(w, r)
		})
	}
}

func SecurityHeadersMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("X-Frame-Options", "DENY")
			w.Header().Set("X-XSS-Protection", "1; mode=block")
			next.ServeHTTP(w, r)
		})
	}
}

func generateRequestID() string {
	// Simplified - in Production würde man UUID verwenden
	return "req-" + randomString(16)
}

func randomString(_ int) string {
	// Simplified
	return "xxxxxxxxxxxxxxxx"
}
