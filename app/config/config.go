package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds all application configuration loaded from environment variables.
type Config struct {
	GatewayAddr           string
	DatabasePath          string
	GatewayTimeout        time.Duration
	MaxRetries            int
	LogLevel              string
	TLSCertFile           string
	TLSKeyFile            string
	TLSCAFile             string
	ObservabilityEnabled  bool
	OTLPEndpoint          string
	ServiceVersion        string
	DeploymentEnvironment string
	MetricExportInterval  time.Duration
}

// Load reads configuration from environment variables with sensible defaults.
func Load() *Config {
	return &Config{
		GatewayAddr:           envOrDefault("GATEWAY_ADDR", "localhost:8583"),
		DatabasePath:          envOrDefault("DATABASE_PATH", "transactions.db"),
		GatewayTimeout:        envDurationOrDefault("GATEWAY_TIMEOUT", 30*time.Second),
		MaxRetries:            envIntOrDefault("MAX_RETRIES", 3),
		LogLevel:              envOrDefault("LOG_LEVEL", "info"),
		TLSCertFile:           os.Getenv("TLS_CERT_FILE"),
		TLSKeyFile:            os.Getenv("TLS_KEY_FILE"),
		TLSCAFile:             os.Getenv("TLS_CA_FILE"),
		ObservabilityEnabled:  envBoolOrDefault("OTEL_ENABLED", false),
		OTLPEndpoint:          envOrDefault("OTEL_EXPORTER_OTLP_ENDPOINT", "http://localhost:4318"),
		ServiceVersion:        envOrDefault("OTEL_SERVICE_VERSION", "dev"),
		DeploymentEnvironment: envOrDefault("OTEL_ENVIRONMENT", "development"),
		MetricExportInterval:  envDurationOrDefault("OTEL_METRIC_EXPORT_INTERVAL", 2*time.Second),
	}
}

func envOrDefault(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

func envIntOrDefault(key string, defaultVal int) int {
	v := os.Getenv(key)
	if v == "" {
		return defaultVal
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return defaultVal
	}
	return n
}

func envDurationOrDefault(key string, defaultVal time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return defaultVal
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return defaultVal
	}
	return d
}

func envBoolOrDefault(key string, defaultVal bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return defaultVal
	}

	parsed, err := strconv.ParseBool(v)
	if err != nil {
		return defaultVal
	}
	return parsed
}
