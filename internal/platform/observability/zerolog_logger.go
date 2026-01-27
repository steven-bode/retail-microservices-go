package observability

import (
	"context"
	"io"
	"os"

	"github.com/rs/zerolog"
)

// ZerologLogger ist die zerolog-Implementierung von Logger
type ZerologLogger struct {
	logger zerolog.Logger
}

func NewZerologLogger(config LoggerConfig) Logger {
	var output io.Writer = config.Output
	if output == nil {
		output = os.Stdout
	}

	// Configure zerolog
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix

	var zlog zerolog.Logger
	if config.Format == LogFormatText {
		output = zerolog.ConsoleWriter{Out: output}
	}

	zlog = zerolog.New(output).With().
		Timestamp().
		Str("service", config.Service).
		Str("version", config.Version).
		Str("environment", config.Environment).
		Logger()

	// Set log level
	switch config.Level {
	case LogLevelDebug:
		zlog = zlog.Level(zerolog.DebugLevel)
	case LogLevelInfo:
		zlog = zlog.Level(zerolog.InfoLevel)
	case LogLevelWarn:
		zlog = zlog.Level(zerolog.WarnLevel)
	case LogLevelError:
		zlog = zlog.Level(zerolog.ErrorLevel)
	case LogLevelFatal:
		zlog = zlog.Level(zerolog.FatalLevel)
	default:
		zlog = zlog.Level(zerolog.InfoLevel)
	}

	return &ZerologLogger{logger: zlog}
}

func (l *ZerologLogger) Debug(msg string, fields ...Field) {
	event := l.logger.Debug()
	for _, field := range fields {
		event = addField(event, field)
	}
	event.Msg(msg)
}

func (l *ZerologLogger) Info(msg string, fields ...Field) {
	event := l.logger.Info()
	for _, field := range fields {
		event = addField(event, field)
	}
	event.Msg(msg)
}

func (l *ZerologLogger) Warn(msg string, fields ...Field) {
	event := l.logger.Warn()
	for _, field := range fields {
		event = addField(event, field)
	}
	event.Msg(msg)
}

func (l *ZerologLogger) Error(msg string, err error, fields ...Field) {
	event := l.logger.Error()
	if err != nil {
		event = event.Err(err)
	}
	for _, field := range fields {
		event = addField(event, field)
	}
	event.Msg(msg)
}

func (l *ZerologLogger) Fatal(msg string, err error, fields ...Field) {
	event := l.logger.Fatal()
	if err != nil {
		event = event.Err(err)
	}
	for _, field := range fields {
		event = addField(event, field)
	}
	event.Msg(msg)
}

func (l *ZerologLogger) With(fields ...Field) Logger {
	ctx := l.logger.With()
	for _, field := range fields {
		ctx = addFieldToContext(ctx, field)
	}
	return &ZerologLogger{logger: ctx.Logger()}
}

func (l *ZerologLogger) WithContext(ctx context.Context) Logger {
	fields := []Field{}

	if traceID := GetTraceID(ctx); traceID != "" {
		fields = append(fields, String("trace_id", traceID))
	}
	if requestID := GetRequestID(ctx); requestID != "" {
		fields = append(fields, String("request_id", requestID))
	}
	if eventID := GetEventID(ctx); eventID != "" {
		fields = append(fields, String("event_id", eventID))
	}

	if len(fields) == 0 {
		return l
	}

	return l.With(fields...)
}

// Helper functions
func addField(event *zerolog.Event, field Field) *zerolog.Event {
	switch v := field.Value.(type) {
	case string:
		return event.Str(field.Key, v)
	case int:
		return event.Int(field.Key, v)
	case int64:
		return event.Int64(field.Key, v)
	case float64:
		return event.Float64(field.Key, v)
	case bool:
		return event.Bool(field.Key, v)
	case error:
		return event.AnErr(field.Key, v)
	default:
		return event.Interface(field.Key, v)
	}
}

func addFieldToContext(ctx zerolog.Context, field Field) zerolog.Context {
	switch v := field.Value.(type) {
	case string:
		return ctx.Str(field.Key, v)
	case int:
		return ctx.Int(field.Key, v)
	case int64:
		return ctx.Int64(field.Key, v)
	case float64:
		return ctx.Float64(field.Key, v)
	case bool:
		return ctx.Bool(field.Key, v)
	case error:
		return ctx.AnErr(field.Key, v)
	default:
		return ctx.Interface(field.Key, v)
	}
}
