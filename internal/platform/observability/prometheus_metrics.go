package observability

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// PrometheusMetrics ist die Prometheus-Implementierung von MetricsCollector
type PrometheusMetrics struct {
	// HTTP Metrics
	httpRequestDuration *prometheus.HistogramVec
	httpRequestsTotal   *prometheus.CounterVec
	httpErrorsTotal     *prometheus.CounterVec

	// Database Metrics
	dbQueryDuration *prometheus.HistogramVec
	dbErrorsTotal   *prometheus.CounterVec
	dbConnections   *prometheus.GaugeVec

	// Messaging Metrics
	eventPublishDuration *prometheus.HistogramVec
	eventConsumeDuration *prometheus.HistogramVec
	eventErrorsTotal     *prometheus.CounterVec
	outboxBacklog        prometheus.Gauge
	consumerLag          prometheus.Gauge
	processedEventsTotal *prometheus.CounterVec

	// Business Metrics
	businessMetrics *prometheus.GaugeVec
}

func NewPrometheusMetrics(namespace, subsystem string) MetricsCollector {
	return &PrometheusMetrics{
		httpRequestDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: namespace,
				Subsystem: subsystem,
				Name:      "http_request_duration_seconds",
				Help:      "HTTP request duration in seconds",
				Buckets:   prometheus.DefBuckets,
			},
			[]string{"method", "path", "status"},
		),
		httpRequestsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Subsystem: subsystem,
				Name:      "http_requests_total",
				Help:      "Total HTTP requests",
			},
			[]string{"method", "path", "status"},
		),
		httpErrorsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Subsystem: subsystem,
				Name:      "http_errors_total",
				Help:      "Total HTTP errors",
			},
			[]string{"method", "path", "error_type"},
		),
		dbQueryDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: namespace,
				Subsystem: subsystem,
				Name:      "db_query_duration_seconds",
				Help:      "Database query duration in seconds",
				Buckets:   []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1},
			},
			[]string{"operation"},
		),
		dbErrorsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Subsystem: subsystem,
				Name:      "db_errors_total",
				Help:      "Total database errors",
			},
			[]string{"operation", "error_type"},
		),
		dbConnections: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Namespace: namespace,
				Subsystem: subsystem,
				Name:      "db_connections",
				Help:      "Current database connections",
			},
			[]string{"state"},
		),
		eventPublishDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: namespace,
				Subsystem: subsystem,
				Name:      "event_publish_duration_seconds",
				Help:      "Event publish duration in seconds",
				Buckets:   []float64{.001, .005, .01, .025, .05, .1, .25, .5},
			},
			[]string{"event_type"},
		),
		eventConsumeDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: namespace,
				Subsystem: subsystem,
				Name:      "event_consume_duration_seconds",
				Help:      "Event consume duration in seconds",
				Buckets:   []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1},
			},
			[]string{"event_type"},
		),
		eventErrorsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Subsystem: subsystem,
				Name:      "event_errors_total",
				Help:      "Total event processing errors",
			},
			[]string{"event_type", "error_type"},
		),
		outboxBacklog: promauto.NewGauge(
			prometheus.GaugeOpts{
				Namespace: namespace,
				Subsystem: subsystem,
				Name:      "outbox_backlog",
				Help:      "Number of unpublished events in outbox",
			},
		),
		consumerLag: promauto.NewGauge(
			prometheus.GaugeOpts{
				Namespace: namespace,
				Subsystem: subsystem,
				Name:      "consumer_lag_seconds",
				Help:      "Consumer lag in seconds",
			},
		),
		processedEventsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Subsystem: subsystem,
				Name:      "processed_events_total",
				Help:      "Total processed events",
			},
			[]string{"event_type"},
		),
		businessMetrics: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Namespace: namespace,
				Subsystem: subsystem,
				Name:      "business_metric",
				Help:      "Business-specific metrics",
			},
			[]string{"name", "label"},
		),
	}
}

// HTTP Metrics
func (m *PrometheusMetrics) RecordHTTPRequest(method, path string, statusCode int, duration time.Duration) {
	status := statusCodeToString(statusCode)
	m.httpRequestDuration.WithLabelValues(method, path, status).Observe(duration.Seconds())
	m.httpRequestsTotal.WithLabelValues(method, path, status).Inc()
}

func (m *PrometheusMetrics) RecordHTTPError(method, path string, errorType string) {
	m.httpErrorsTotal.WithLabelValues(method, path, errorType).Inc()
}

// Database Metrics
func (m *PrometheusMetrics) RecordDBQuery(operation string, duration time.Duration) {
	m.dbQueryDuration.WithLabelValues(operation).Observe(duration.Seconds())
}

func (m *PrometheusMetrics) RecordDBError(operation string, errorType string) {
	m.dbErrorsTotal.WithLabelValues(operation, errorType).Inc()
}

func (m *PrometheusMetrics) RecordDBConnection(state string, count int) {
	m.dbConnections.WithLabelValues(state).Set(float64(count))
}

// Messaging Metrics
func (m *PrometheusMetrics) RecordEventPublished(eventType string, duration time.Duration) {
	m.eventPublishDuration.WithLabelValues(eventType).Observe(duration.Seconds())
	m.processedEventsTotal.WithLabelValues(eventType).Inc()
}

func (m *PrometheusMetrics) RecordEventConsumed(eventType string, duration time.Duration) {
	m.eventConsumeDuration.WithLabelValues(eventType).Observe(duration.Seconds())
	m.processedEventsTotal.WithLabelValues(eventType).Inc()
}

func (m *PrometheusMetrics) RecordEventError(eventType string, errorType string) {
	m.eventErrorsTotal.WithLabelValues(eventType, errorType).Inc()
}

func (m *PrometheusMetrics) RecordOutboxBacklog(count int) {
	m.outboxBacklog.Set(float64(count))
}

func (m *PrometheusMetrics) RecordConsumerLag(seconds float64) {
	m.consumerLag.Set(seconds)
}

// Business Metrics
func (m *PrometheusMetrics) RecordBusinessMetric(name string, value float64, labels map[string]string) {
	labelStr := ""
	for k, v := range labels {
		labelStr += k + "=" + v + ","
	}
	m.businessMetrics.WithLabelValues(name, labelStr).Set(value)
}

// Helper
func statusCodeToString(code int) string {
	if code >= 200 && code < 300 {
		return "2xx"
	} else if code >= 300 && code < 400 {
		return "3xx"
	} else if code >= 400 && code < 500 {
		return "4xx"
	} else if code >= 500 {
		return "5xx"
	}
	return "unknown"
}
