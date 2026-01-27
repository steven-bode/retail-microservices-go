package observability

import (
	"context"
	"io"

	"github.com/google/uuid"
)

type Logger interface {
	// Debug loggt eine Debug-Nachricht
	Debug(msg string, fields ...Field)

	// Info loggt eine Info-Nachricht
	Info(msg string, fields ...Field)

	// Warn loggt eine Warning
	Warn(msg string, fields ...Field)

	// Error loggt einen Fehler
	Error(msg string, err error, fields ...Field)
	Fatal(msg string, err error, fields ...Field)

	With(fields ...Field) Logger
	WithContext(ctx context.Context) Logger
}

type Field struct {
	Key   string
	Value interface{}
}

// Häufig verwendete Field Constructors
func String(key, value string) Field {
	return Field{Key: key, Value: value}
}

func Int(key string, value int) Field {
	return Field{Key: key, Value: value}
}

func Int64(key string, value int64) Field {
	return Field{Key: key, Value: value}
}

func Float64(key string, value float64) Field {
	return Field{Key: key, Value: value}
}

func Bool(key string, value bool) Field {
	return Field{Key: key, Value: value}
}

func Err(err error) Field {
	return Field{Key: "error", Value: err}
}

func UUID(key string, value uuid.UUID) Field {
	return Field{Key: key, Value: value.String()}
}

func Any(key string, value interface{}) Field {
	return Field{Key: key, Value: value}
}

// LoggerConfig konfiguriert den Logger
type LoggerConfig struct {
	Level       LogLevel
	Format      LogFormat
	Output      io.Writer
	Service     string
	Version     string
	Environment string
}

// LogLevel definiert das Logging-Level
type LogLevel string

const (
	LogLevelDebug LogLevel = "debug"
	LogLevelInfo  LogLevel = "info"
	LogLevelWarn  LogLevel = "warn"
	LogLevelError LogLevel = "error"
	LogLevelFatal LogLevel = "fatal"
)

// LogFormat definiert das Output-Format
type LogFormat string

const (
	LogFormatJSON LogFormat = "json"
	LogFormatText LogFormat = "text"
)

// Context Keys für Correlation IDs
type contextKey string

const (
	TraceIDKey       contextKey = "trace_id"
	RequestIDKey     contextKey = "request_id"
	EventIDKey       contextKey = "event_id"
	CorrelationIDKey contextKey = "correlation_id"
)

// WithTraceID fügt eine Trace ID zum Context hinzu
func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, TraceIDKey, traceID)
}

// WithRequestID fügt eine Request ID zum Context hinzu
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, RequestIDKey, requestID)
}

// WithEventID fügt eine Event ID zum Context hinzu
func WithEventID(ctx context.Context, eventID string) context.Context {
	return context.WithValue(ctx, EventIDKey, eventID)
}

// GetTraceID extrahiert die Trace ID aus dem Context
func GetTraceID(ctx context.Context) string {
	if id, ok := ctx.Value(TraceIDKey).(string); ok {
		return id
	}
	return ""
}

// GetRequestID extrahiert die Request ID aus dem Context
func GetRequestID(ctx context.Context) string {
	if id, ok := ctx.Value(RequestIDKey).(string); ok {
		return id
	}
	return ""
}

// GetEventID extrahiert die Event ID aus dem Context
func GetEventID(ctx context.Context) string {
	if id, ok := ctx.Value(EventIDKey).(string); ok {
		return id
	}
	return ""
}
