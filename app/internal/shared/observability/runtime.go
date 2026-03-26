package observability

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
)

// RuntimeConfig controls the OpenTelemetry runtime.
type RuntimeConfig struct {
	Enabled              bool
	ServiceName          string
	ServiceVersion       string
	Environment          string
	OTLPEndpoint         string
	MetricExportInterval time.Duration
}

// Runtime owns the OpenTelemetry providers for a single process.
type Runtime struct {
	shutdown func(context.Context) error
}

// NewRuntime configures the global OpenTelemetry providers and propagators.
func NewRuntime(ctx context.Context, cfg RuntimeConfig) (*Runtime, error) {
	otel.SetTextMapPropagator(propagation.TraceContext{})

	if !cfg.Enabled {
		return &Runtime{shutdown: func(context.Context) error { return nil }}, nil
	}
	if cfg.ServiceName == "" {
		return nil, errors.New("service name is required when observability is enabled")
	}
	if cfg.OTLPEndpoint == "" {
		return nil, errors.New("OTLP endpoint is required when observability is enabled")
	}

	res, err := resource.Merge(
		resource.Default(),
		resource.NewSchemaless(
			semconv.ServiceNameKey.String(cfg.ServiceName),
			semconv.ServiceVersionKey.String(cfg.ServiceVersion),
			attribute.String("deployment.environment", cfg.Environment),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("build otel resource: %w", err)
	}

	traceExporter, err := otlptracehttp.New(ctx, otlptracehttp.WithEndpointURL(cfg.OTLPEndpoint))
	if err != nil {
		return nil, fmt.Errorf("create trace exporter: %w", err)
	}

	metricExporter, err := otlpmetrichttp.New(ctx, otlpmetrichttp.WithEndpointURL(cfg.OTLPEndpoint))
	if err != nil {
		return nil, fmt.Errorf("create metric exporter: %w", err)
	}

	traceProvider := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(traceExporter),
		sdktrace.WithResource(res),
	)
	reader := metric.NewPeriodicReader(metricExporter, metric.WithInterval(cfg.MetricExportInterval))
	meterProvider := metric.NewMeterProvider(
		metric.WithReader(reader),
		metric.WithResource(res),
	)

	otel.SetTracerProvider(traceProvider)
	otel.SetMeterProvider(meterProvider)

	return &Runtime{
		shutdown: func(ctx context.Context) error {
			return errors.Join(
				meterProvider.ForceFlush(ctx),
				traceProvider.ForceFlush(ctx),
				meterProvider.Shutdown(ctx),
				traceProvider.Shutdown(ctx),
			)
		},
	}, nil
}

// Shutdown flushes and shuts down the configured providers.
func (r *Runtime) Shutdown(ctx context.Context) error {
	if r == nil || r.shutdown == nil {
		return nil
	}
	return r.shutdown(ctx)
}
