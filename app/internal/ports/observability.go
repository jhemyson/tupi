package ports

import "context"

// Logger provides structured logging capabilities.
type Logger interface {
	// Info logs an informational message with optional key-value pairs.
	Info(ctx context.Context, msg string, args ...any)

	// Error logs an error message with optional key-value pairs.
	Error(ctx context.Context, msg string, args ...any)

	// Warn logs a warning message with optional key-value pairs.
	Warn(ctx context.Context, msg string, args ...any)
}

// Span represents a tracing span for distributed tracing.
type Span interface {
	// End marks the span as complete.
	End()

	// SetError records an error on the span.
	SetError(err error)

	// SetAttribute sets a key-value attribute on the span.
	SetAttribute(key string, value string)
}

// Tracer creates tracing spans for observability.
type Tracer interface {
	// StartSpan creates a new span with the given name and returns the
	// updated context and the span. The caller must call span.End() when done.
	StartSpan(ctx context.Context, name string) (context.Context, Span)
}

// MetricsRecorder records transaction and validation metrics.
type MetricsRecorder interface {
	// RecordTransaction records metrics for a completed transaction.
	RecordTransaction(ctx context.Context, result string, duration float64)

	// RecordValidationError records metrics for a validation failure.
	RecordValidationError(ctx context.Context, validationType string)
}
