package observability

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// OTelMetrics records metrics using the global OpenTelemetry meter provider.
type OTelMetrics struct {
	transactions     metric.Int64Counter
	transactionDur   metric.Float64Histogram
	validationErrors metric.Int64Counter
	retryAttempts    metric.Int64Counter
}

var _ MetricsRecorder = (*OTelMetrics)(nil)

// NewOTelMetrics creates instruments for transaction-level metrics.
func NewOTelMetrics(scope string) *OTelMetrics {
	meter := otel.Meter(scope)

	transactions, err := meter.Int64Counter(
		"emv_transactions_total",
		metric.WithDescription("Total number of EMV transactions by result."),
	)
	if err != nil {
		return &OTelMetrics{}
	}

	transactionDur, err := meter.Float64Histogram(
		"emv_transaction_duration_seconds",
		metric.WithDescription("End-to-end EMV transaction duration in seconds."),
		metric.WithUnit("s"),
	)
	if err != nil {
		return &OTelMetrics{}
	}

	validationErrors, err := meter.Int64Counter(
		"emv_validation_errors_total",
		metric.WithDescription("Validation errors by validation type."),
	)
	if err != nil {
		return &OTelMetrics{}
	}

	retryAttempts, err := meter.Int64Counter(
		"emv_retry_attempts_total",
		metric.WithDescription("Retry attempts by outcome."),
	)
	if err != nil {
		return &OTelMetrics{}
	}

	return &OTelMetrics{
		transactions:     transactions,
		transactionDur:   transactionDur,
		validationErrors: validationErrors,
		retryAttempts:    retryAttempts,
	}
}

// RecordTransaction records the transaction result and its duration.
func (m *OTelMetrics) RecordTransaction(ctx context.Context, result string, duration float64) {
	if m.transactions != nil {
		m.transactions.Add(ctx, 1, metric.WithAttributes(attribute.String("result", result)))
	}
	if m.transactionDur != nil {
		m.transactionDur.Record(ctx, duration, metric.WithAttributes(attribute.String("result", result)))
	}
}

// RecordValidationError records a validation error.
func (m *OTelMetrics) RecordValidationError(ctx context.Context, validationType string) {
	if m.validationErrors == nil {
		return
	}
	m.validationErrors.Add(ctx, 1, metric.WithAttributes(attribute.String("validation_type", validationType)))
}

// RecordRetryAttempt records a retry attempt outcome.
func (m *OTelMetrics) RecordRetryAttempt(ctx context.Context, outcome string) {
	if m.retryAttempts == nil {
		return
	}
	m.retryAttempts.Add(ctx, 1, metric.WithAttributes(attribute.String("outcome", outcome)))
}

var _ GatewayMetricsRecorder = (*GatewayMetrics)(nil)

// GatewayMetrics records gateway-specific metrics.
type GatewayMetrics struct {
	requests      metric.Int64Counter
	duration      metric.Float64Histogram
	responseCodes metric.Int64Counter
}

// NewGatewayMetrics creates instruments for gateway metrics.
func NewGatewayMetrics(scope string) *GatewayMetrics {
	meter := otel.Meter(scope)

	requests, err := meter.Int64Counter(
		"emv_gateway_requests_total",
		metric.WithDescription("Gateway requests handled by outcome."),
	)
	if err != nil {
		return &GatewayMetrics{}
	}

	duration, err := meter.Float64Histogram(
		"emv_gateway_duration_seconds",
		metric.WithDescription("Gateway request duration in seconds."),
		metric.WithUnit("s"),
	)
	if err != nil {
		return &GatewayMetrics{}
	}

	responseCodes, err := meter.Int64Counter(
		"emv_gateway_response_codes_total",
		metric.WithDescription("Gateway response codes emitted by the mock gateway."),
	)
	if err != nil {
		return &GatewayMetrics{}
	}

	return &GatewayMetrics{
		requests:      requests,
		duration:      duration,
		responseCodes: responseCodes,
	}
}

// RecordRequest records a gateway request outcome, response code, and duration.
func (m *GatewayMetrics) RecordRequest(ctx context.Context, outcome, responseCode string, duration float64) {
	attrs := []attribute.KeyValue{attribute.String("outcome", outcome)}
	if responseCode != "" {
		attrs = append(attrs, attribute.String("response_code", responseCode))
	}

	if m.requests != nil {
		m.requests.Add(ctx, 1, metric.WithAttributes(attrs...))
	}
	if m.duration != nil {
		m.duration.Record(ctx, duration, metric.WithAttributes(attrs...))
	}
	if m.responseCodes != nil && responseCode != "" {
		m.responseCodes.Add(ctx, 1, metric.WithAttributes(attribute.String("response_code", responseCode)))
	}
}

var _ RepositoryMetricsRecorder = (*RepositoryMetrics)(nil)

// RepositoryMetrics records SQLite repository metrics.
type RepositoryMetrics struct {
	operations metric.Int64Counter
	duration   metric.Float64Histogram
}

// NewRepositoryMetrics creates instruments for repository metrics.
func NewRepositoryMetrics(scope string) *RepositoryMetrics {
	meter := otel.Meter(scope)

	operations, err := meter.Int64Counter(
		"emv_repository_operations_total",
		metric.WithDescription("Repository operations by operation and outcome."),
	)
	if err != nil {
		return &RepositoryMetrics{}
	}

	duration, err := meter.Float64Histogram(
		"emv_repository_duration_seconds",
		metric.WithDescription("Repository operation duration in seconds."),
		metric.WithUnit("s"),
	)
	if err != nil {
		return &RepositoryMetrics{}
	}

	return &RepositoryMetrics{
		operations: operations,
		duration:   duration,
	}
}

// RecordOperation records a repository operation outcome and duration.
func (m *RepositoryMetrics) RecordOperation(ctx context.Context, operation, outcome string, duration float64) {
	attrs := metric.WithAttributes(
		attribute.String("operation", operation),
		attribute.String("outcome", outcome),
	)
	if m.operations != nil {
		m.operations.Add(ctx, 1, attrs)
	}
	if m.duration != nil {
		m.duration.Record(ctx, duration, attrs)
	}
}
