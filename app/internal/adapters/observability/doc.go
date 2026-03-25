// Package observability provides logging, tracing, and metrics adapters.
//
// Current implementations:
//   - SlogLogger: structured JSON logging via Go stdlib slog
//   - NoopTracer: placeholder for OpenTelemetry tracing (Jaeger)
//   - NoopMetrics: placeholder for OpenTelemetry metrics (Prometheus)
package observability
