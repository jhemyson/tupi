package observability

import (
	"context"

	"github.com/jhemyson/emv-processor/internal/ports"
)

// NoopMetrics is a no-operation metrics recorder for use when metrics are not configured.
// It will be replaced by an OpenTelemetry/Prometheus implementation in a future task.
type NoopMetrics struct{}

var _ ports.MetricsRecorder = (*NoopMetrics)(nil)

// NewNoopMetrics creates a new NoopMetrics.
func NewNoopMetrics() *NoopMetrics {
	return &NoopMetrics{}
}

// RecordTransaction is a no-op.
func (m *NoopMetrics) RecordTransaction(_ context.Context, _ string, _ float64) {}

// RecordValidationError is a no-op.
func (m *NoopMetrics) RecordValidationError(_ context.Context, _ string) {}
