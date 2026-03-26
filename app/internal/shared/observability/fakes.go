package observability

import (
	"context"
	"sync"
)

// LogEntry records a single log call for test assertions.
type LogEntry struct {
	Level string
	Msg   string
	Args  []any
}

// FakeLogger records log calls for test verification.
type FakeLogger struct {
	mu      sync.Mutex
	Entries []LogEntry
}

var _ Logger = (*FakeLogger)(nil)

// Info records an info log entry.
func (l *FakeLogger) Info(_ context.Context, msg string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.Entries = append(l.Entries, LogEntry{Level: "info", Msg: msg, Args: args})
}

// Error records an error log entry.
func (l *FakeLogger) Error(_ context.Context, msg string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.Entries = append(l.Entries, LogEntry{Level: "error", Msg: msg, Args: args})
}

// Warn records a warning log entry.
func (l *FakeLogger) Warn(_ context.Context, msg string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.Entries = append(l.Entries, LogEntry{Level: "warn", Msg: msg, Args: args})
}

// SpanRecord records a tracing span for test assertions.
type SpanRecord struct {
	Name       string
	Ended      bool
	Error      error
	Attributes map[string]string
}

// FakeTracer records spans created during tests.
type FakeTracer struct {
	mu    sync.Mutex
	Spans []*SpanRecord
}

var _ Tracer = (*FakeTracer)(nil)

// StartSpan creates a tracked fake span.
func (t *FakeTracer) StartSpan(ctx context.Context, name string) (context.Context, Span) {
	t.mu.Lock()
	defer t.mu.Unlock()

	record := &SpanRecord{
		Name:       name,
		Attributes: make(map[string]string),
	}
	t.Spans = append(t.Spans, record)
	return ctx, &FakeSpan{record: record}
}

// FakeSpan implements Span for testing.
type FakeSpan struct {
	record *SpanRecord
}

var _ Span = (*FakeSpan)(nil)

// End marks the span as ended.
func (s *FakeSpan) End() {
	s.record.Ended = true
}

// SetError records an error on the span.
func (s *FakeSpan) SetError(err error) {
	s.record.Error = err
}

// SetAttribute records a key-value attribute on the span.
func (s *FakeSpan) SetAttribute(key string, value string) {
	s.record.Attributes[key] = value
}

// TransactionMetric records a metric for a completed transaction.
type TransactionMetric struct {
	Result   string
	Duration float64
}

// ValidationErrorMetric records a metric for a validation error.
type ValidationErrorMetric struct {
	ValidationType string
}

// FakeMetrics records metrics calls for test verification.
type FakeMetrics struct {
	mu               sync.Mutex
	Transactions     []TransactionMetric
	ValidationErrors []ValidationErrorMetric
	RetryAttempts    []string
}

var _ MetricsRecorder = (*FakeMetrics)(nil)

// RecordTransaction records a transaction metric.
func (m *FakeMetrics) RecordTransaction(_ context.Context, result string, duration float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Transactions = append(m.Transactions, TransactionMetric{Result: result, Duration: duration})
}

// RecordValidationError records a validation error metric.
func (m *FakeMetrics) RecordValidationError(_ context.Context, validationType string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ValidationErrors = append(m.ValidationErrors, ValidationErrorMetric{ValidationType: validationType})
}

// RecordRetryAttempt records a retry attempt outcome.
func (m *FakeMetrics) RecordRetryAttempt(_ context.Context, outcome string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.RetryAttempts = append(m.RetryAttempts, outcome)
}

// RepositoryOperationMetric records a single repository operation for test assertions.
type RepositoryOperationMetric struct {
	Operation string
	Outcome   string
	Duration  float64
}

// FakeRepositoryMetrics records repository metrics calls for test verification.
type FakeRepositoryMetrics struct {
	mu         sync.Mutex
	Operations []RepositoryOperationMetric
}

var _ RepositoryMetricsRecorder = (*FakeRepositoryMetrics)(nil)

// RecordOperation records a repository operation metric.
func (m *FakeRepositoryMetrics) RecordOperation(_ context.Context, operation, outcome string, duration float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Operations = append(m.Operations, RepositoryOperationMetric{Operation: operation, Outcome: outcome, Duration: duration})
}
