package observability

import (
	"context"

	"github.com/jhemyson/emv-processor/internal/ports"
)

// NoopTracer is a no-operation tracer for use when tracing is not configured.
// It will be replaced by an OpenTelemetry implementation in a future task.
type NoopTracer struct{}

var _ ports.Tracer = (*NoopTracer)(nil)

// NewNoopTracer creates a new NoopTracer.
func NewNoopTracer() *NoopTracer {
	return &NoopTracer{}
}

// StartSpan returns the context unchanged and a no-op span.
func (t *NoopTracer) StartSpan(ctx context.Context, _ string) (context.Context, ports.Span) {
	return ctx, &noopSpan{}
}

type noopSpan struct{}

var _ ports.Span = (*noopSpan)(nil)

func (s *noopSpan) End()                              {}
func (s *noopSpan) SetError(_ error)                  {}
func (s *noopSpan) SetAttribute(_ string, _ string) {}
