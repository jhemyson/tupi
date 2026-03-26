package observability

import "context"

type Logger interface {
	Info(ctx context.Context, msg string, args ...any)
	Error(ctx context.Context, msg string, args ...any)
	Warn(ctx context.Context, msg string, args ...any)
}

type Span interface {
	End()
	SetError(err error)
	SetAttribute(key string, value string)
}

type Tracer interface {
	StartSpan(ctx context.Context, name string) (context.Context, Span)
}

type MetricsRecorder interface {
	RecordTransaction(ctx context.Context, result string, duration float64)
	RecordValidationError(ctx context.Context, validationType string)
	RecordRetryAttempt(ctx context.Context, outcome string)
}

type GatewayMetricsRecorder interface {
	RecordRequest(ctx context.Context, outcome, responseCode string, duration float64)
}

type RepositoryMetricsRecorder interface {
	RecordOperation(ctx context.Context, operation, outcome string, duration float64)
}
