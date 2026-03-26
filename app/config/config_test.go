package config

import (
	"testing"
	"time"
)

func TestLoad_Defaults(t *testing.T) {
	cfg := Load()

	if cfg.GatewayAddr != "localhost:8583" {
		t.Errorf("GatewayAddr = %q, want %q", cfg.GatewayAddr, "localhost:8583")
	}
	if cfg.DatabasePath != "transactions.db" {
		t.Errorf("DatabasePath = %q, want %q", cfg.DatabasePath, "transactions.db")
	}
	if cfg.GatewayTimeout != 30*time.Second {
		t.Errorf("GatewayTimeout = %v, want %v", cfg.GatewayTimeout, 30*time.Second)
	}
	if cfg.MaxRetries != 3 {
		t.Errorf("MaxRetries = %d, want %d", cfg.MaxRetries, 3)
	}
	if cfg.LogLevel != "info" {
		t.Errorf("LogLevel = %q, want %q", cfg.LogLevel, "info")
	}
	if cfg.TLSCertFile != "" {
		t.Errorf("TLSCertFile = %q, want empty", cfg.TLSCertFile)
	}
	if cfg.TLSKeyFile != "" {
		t.Errorf("TLSKeyFile = %q, want empty", cfg.TLSKeyFile)
	}
	if cfg.TLSCAFile != "" {
		t.Errorf("TLSCAFile = %q, want empty", cfg.TLSCAFile)
	}
	if cfg.ObservabilityEnabled {
		t.Error("ObservabilityEnabled = true, want false")
	}
	if cfg.OTLPEndpoint != "http://localhost:4318" {
		t.Errorf("OTLPEndpoint = %q, want %q", cfg.OTLPEndpoint, "http://localhost:4318")
	}
	if cfg.ServiceVersion != "dev" {
		t.Errorf("ServiceVersion = %q, want %q", cfg.ServiceVersion, "dev")
	}
	if cfg.DeploymentEnvironment != "development" {
		t.Errorf("DeploymentEnvironment = %q, want %q", cfg.DeploymentEnvironment, "development")
	}
	if cfg.MetricExportInterval != 2*time.Second {
		t.Errorf("MetricExportInterval = %v, want %v", cfg.MetricExportInterval, 2*time.Second)
	}
}

func TestLoad_WithEnvVars(t *testing.T) {
	t.Setenv("GATEWAY_ADDR", "10.0.0.1:9999")
	t.Setenv("DATABASE_PATH", "/tmp/test.db")
	t.Setenv("GATEWAY_TIMEOUT", "5s")
	t.Setenv("MAX_RETRIES", "7")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("TLS_CERT_FILE", "/certs/cert.pem")
	t.Setenv("TLS_KEY_FILE", "/certs/key.pem")
	t.Setenv("TLS_CA_FILE", "/certs/ca.pem")
	t.Setenv("OTEL_ENABLED", "true")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://otel-collector:4318")
	t.Setenv("OTEL_SERVICE_VERSION", "1.2.3")
	t.Setenv("OTEL_ENVIRONMENT", "docker")
	t.Setenv("OTEL_METRIC_EXPORT_INTERVAL", "1s")

	cfg := Load()

	if cfg.GatewayAddr != "10.0.0.1:9999" {
		t.Errorf("GatewayAddr = %q, want %q", cfg.GatewayAddr, "10.0.0.1:9999")
	}
	if cfg.DatabasePath != "/tmp/test.db" {
		t.Errorf("DatabasePath = %q, want %q", cfg.DatabasePath, "/tmp/test.db")
	}
	if cfg.GatewayTimeout != 5*time.Second {
		t.Errorf("GatewayTimeout = %v, want %v", cfg.GatewayTimeout, 5*time.Second)
	}
	if cfg.MaxRetries != 7 {
		t.Errorf("MaxRetries = %d, want %d", cfg.MaxRetries, 7)
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("LogLevel = %q, want %q", cfg.LogLevel, "debug")
	}
	if cfg.TLSCertFile != "/certs/cert.pem" {
		t.Errorf("TLSCertFile = %q, want %q", cfg.TLSCertFile, "/certs/cert.pem")
	}
	if cfg.TLSKeyFile != "/certs/key.pem" {
		t.Errorf("TLSKeyFile = %q, want %q", cfg.TLSKeyFile, "/certs/key.pem")
	}
	if cfg.TLSCAFile != "/certs/ca.pem" {
		t.Errorf("TLSCAFile = %q, want %q", cfg.TLSCAFile, "/certs/ca.pem")
	}
	if !cfg.ObservabilityEnabled {
		t.Error("ObservabilityEnabled = false, want true")
	}
	if cfg.OTLPEndpoint != "http://otel-collector:4318" {
		t.Errorf("OTLPEndpoint = %q, want %q", cfg.OTLPEndpoint, "http://otel-collector:4318")
	}
	if cfg.ServiceVersion != "1.2.3" {
		t.Errorf("ServiceVersion = %q, want %q", cfg.ServiceVersion, "1.2.3")
	}
	if cfg.DeploymentEnvironment != "docker" {
		t.Errorf("DeploymentEnvironment = %q, want %q", cfg.DeploymentEnvironment, "docker")
	}
	if cfg.MetricExportInterval != time.Second {
		t.Errorf("MetricExportInterval = %v, want %v", cfg.MetricExportInterval, time.Second)
	}
}

func TestLoad_InvalidIntFallback(t *testing.T) {
	t.Setenv("MAX_RETRIES", "not-a-number")

	cfg := Load()

	if cfg.MaxRetries != 3 {
		t.Errorf("MaxRetries = %d, want default %d", cfg.MaxRetries, 3)
	}
}

func TestLoad_InvalidDurationFallback(t *testing.T) {
	t.Setenv("GATEWAY_TIMEOUT", "not-a-duration")

	cfg := Load()

	if cfg.GatewayTimeout != 30*time.Second {
		t.Errorf("GatewayTimeout = %v, want default %v", cfg.GatewayTimeout, 30*time.Second)
	}
}

func TestLoad_InvalidBoolFallback(t *testing.T) {
	t.Setenv("OTEL_ENABLED", "not-a-bool")

	cfg := Load()

	if cfg.ObservabilityEnabled {
		t.Error("ObservabilityEnabled = true, want default false")
	}
}
