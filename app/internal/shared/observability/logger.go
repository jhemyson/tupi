package observability

import (
	"context"
	"log/slog"
	"os"

	"go.opentelemetry.io/otel/trace"
)

// SlogLogger implements Logger using Go's structured logging (slog).
type SlogLogger struct {
	logger *slog.Logger
}

var _ Logger = (*SlogLogger)(nil)

// NewSlogLogger creates a new SlogLogger with JSON output at the given level.
func NewSlogLogger(level string) *SlogLogger {
	var lvl slog.Level
	switch level {
	case "debug":
		lvl = slog.LevelDebug
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl})
	return &SlogLogger{logger: slog.New(handler)}
}

// Info logs an informational message with optional key-value pairs.
func (l *SlogLogger) Info(ctx context.Context, msg string, args ...any) {
	l.logger.Info(msg, appendTraceContext(ctx, args...)...)
}

// Error logs an error message with optional key-value pairs.
func (l *SlogLogger) Error(ctx context.Context, msg string, args ...any) {
	l.logger.Error(msg, appendTraceContext(ctx, args...)...)
}

// Warn logs a warning message with optional key-value pairs.
func (l *SlogLogger) Warn(ctx context.Context, msg string, args ...any) {
	l.logger.Warn(msg, appendTraceContext(ctx, args...)...)
}

func appendTraceContext(ctx context.Context, args ...any) []any {
	spanCtx := trace.SpanContextFromContext(ctx)
	if !spanCtx.IsValid() {
		return args
	}

	enriched := make([]any, 0, len(args)+4)
	enriched = append(enriched, args...)
	enriched = append(enriched, "trace_id", spanCtx.TraceID().String(), "span_id", spanCtx.SpanID().String())
	return enriched
}
