package observability

import (
	"context"
	"time"
)

type MetricsCollector interface {
	// HTTP Metrics
	RecordHTTPRequest(method, path string, statusCode int, duration time.Duration)
	RecordHTTPError(method, path string, errorType string)

	// Database Metrics
	RecordDBQuery(operation string, duration time.Duration)
	RecordDBError(operation string, errorType string)
	RecordDBConnection(state string, count int)

	// Messaging Metrics
	RecordEventPublished(eventType string, duration time.Duration)
	RecordEventConsumed(eventType string, duration time.Duration)
	RecordEventError(eventType string, errorType string)
	RecordOutboxBacklog(count int)
	RecordConsumerLag(seconds float64)

	// Business Metrics
	RecordBusinessMetric(name string, value float64, labels map[string]string)
}

type Tracer interface {
	// StartSpan startet einen neuen Trace Span
	StartSpan(ctx context.Context, name string, opts ...SpanOption) (Span, context.Context)
}

type Span interface {
	// End beendet den Span
	End()

	// SetAttribute setzt ein Span-Attribut
	SetAttribute(key string, value interface{})

	// SetStatus setzt den Span-Status
	SetStatus(code SpanStatus, description string)

	// RecordError zeichnet einen Fehler auf
	RecordError(err error)

	// AddEvent fügt ein Event zum Span hinzu
	AddEvent(name string, attributes map[string]interface{})
}

// SpanStatus definiert den Status eines Spans
type SpanStatus int

const (
	SpanStatusUnset SpanStatus = iota
	SpanStatusOK
	SpanStatusError
)

// SpanOption konfiguriert einen Span
type SpanOption func(*SpanConfig)

type SpanConfig struct {
	Kind       SpanKind
	Attributes map[string]interface{}
}

// SpanKind definiert die Art des Spans
type SpanKind int

const (
	SpanKindInternal SpanKind = iota
	SpanKindServer
	SpanKindClient
	SpanKindProducer
	SpanKindConsumer
)

func WithSpanKind(kind SpanKind) SpanOption {
	return func(c *SpanConfig) {
		c.Kind = kind
	}
}

// WithAttributes setzt Span-Attribute
func WithAttributes(attrs map[string]interface{}) SpanOption {
	return func(c *SpanConfig) {
		c.Attributes = attrs
	}
}
