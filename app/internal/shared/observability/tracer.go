package observability

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	oteltrace "go.opentelemetry.io/otel/trace"
)

// OTelTracer implements Tracer using the OpenTelemetry SDK.
type OTelTracer struct {
	tracer oteltrace.Tracer
}

var _ Tracer = (*OTelTracer)(nil)

// NewOTelTracer creates an OpenTelemetry-backed tracer using the global provider.
func NewOTelTracer(scope string) *OTelTracer {
	return &OTelTracer{tracer: otel.Tracer(scope)}
}

// StartSpan starts a real OpenTelemetry span.
func (t *OTelTracer) StartSpan(ctx context.Context, name string) (context.Context, Span) {
	ctx, span := t.tracer.Start(ctx, name)
	return ctx, &otelSpan{span: span}
}

type otelSpan struct {
	span oteltrace.Span
}

var _ Span = (*otelSpan)(nil)

func (s *otelSpan) End() {
	s.span.End()
}

func (s *otelSpan) SetError(err error) {
	if err == nil {
		return
	}
	s.span.RecordError(err)
	s.span.SetStatus(codes.Error, err.Error())
}

func (s *otelSpan) SetAttribute(key string, value string) {
	s.span.SetAttributes(attribute.String(key, value))
}
