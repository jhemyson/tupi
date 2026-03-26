// Package container is the composition root that wires all dependencies.
package container

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/jhemyson/emv-processor/config"
	"github.com/jhemyson/emv-processor/internal/payment/infra/cardreader"
	"github.com/jhemyson/emv-processor/internal/payment/infra/database"
	"github.com/jhemyson/emv-processor/internal/payment/infra/gateway"
	"github.com/jhemyson/emv-processor/internal/payment/infra/validator"
	"github.com/jhemyson/emv-processor/internal/payment/usecase"
	sharedatabase "github.com/jhemyson/emv-processor/internal/shared/database"
	"github.com/jhemyson/emv-processor/internal/shared/observability"
	"github.com/jhemyson/emv-processor/pkg/iso8583"
	"github.com/jhemyson/emv-processor/pkg/masker"
)

// Container holds all wired application dependencies.
type Container struct {
	Processor usecase.TransactionProcessor
	closer    func() error
}

// New creates a Container with all production dependencies wired.
func New(cfg *config.Config) (*Container, error) {
	db, err := sharedatabase.OpenSQLite(cfg.DatabasePath)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := sharedatabase.RunMigrations(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	runtime, err := observability.NewRuntime(context.Background(), observability.RuntimeConfig{
		Enabled:              cfg.ObservabilityEnabled,
		ServiceName:          "emv-cli",
		ServiceVersion:       cfg.ServiceVersion,
		Environment:          cfg.DeploymentEnvironment,
		OTLPEndpoint:         cfg.OTLPEndpoint,
		MetricExportInterval: cfg.MetricExportInterval,
	})
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("initialize observability: %w", err)
	}

	var tlsConfig *tls.Config
	if cfg.TLSCertFile != "" && cfg.TLSKeyFile != "" {
		tlsConfig, err = buildTLSConfig(cfg.TLSCertFile, cfg.TLSKeyFile, cfg.TLSCAFile)
		if err != nil {
			_ = runtime.Shutdown(context.Background())
			_ = db.Close()
			return nil, fmt.Errorf("build TLS config: %w", err)
		}
	}

	codec := iso8583.NewCodec()
	gatewayTracer := observability.NewOTelTracer("github.com/jhemyson/emv-processor/payment.gateway")
	gw := gateway.NewClient(
		cfg.GatewayAddr,
		tlsConfig,
		gateway.NewSequentialSTAN(),
		codec,
		gateway.WithClientTracer(gatewayTracer),
	)
	cardReader := cardreader.NewReader()
	panValidator := validator.NewPANValidator()
	expiryValidator := validator.NewExpiryValidator()
	cvmValidator := validator.NewCVMValidator()
	cardValidator := usecase.NewCompositeCardValidator(panValidator, expiryValidator, cvmValidator)

	m := masker.NewMasker()
	logger := observability.NewSlogLogger(cfg.LogLevel)
	tracer := observability.NewOTelTracer("github.com/jhemyson/emv-processor/payment.usecase")
	metrics := observability.NewOTelMetrics("github.com/jhemyson/emv-processor/payment.usecase")

	repoTracer := observability.NewOTelTracer("github.com/jhemyson/emv-processor/payment.repository")
	repoMetrics := observability.NewRepositoryMetrics("github.com/jhemyson/emv-processor/payment.repository")
	repo := database.NewSQLiteRepository(db, repoTracer, repoMetrics)

	proc := usecase.NewProcessTransactionUseCase(
		cardReader, cardValidator, gw, repo, m,
		logger, tracer, metrics,
		usecase.WithTimeout(cfg.GatewayTimeout),
		usecase.WithMaxRetries(cfg.MaxRetries),
	)

	return &Container{
		Processor: proc,
		closer: func() error {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			return errors.Join(repo.Close(), runtime.Shutdown(ctx))
		},
	}, nil
}

// Close releases all resources.
func (c *Container) Close() error {
	if c.closer != nil {
		return c.closer()
	}
	return nil
}

func buildTLSConfig(certFile, keyFile, caFile string) (*tls.Config, error) {
	cert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, fmt.Errorf("load key pair: %w", err)
	}
	tlsCfg := &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
	}
	if caFile != "" {
		caCert, err := os.ReadFile(caFile)
		if err != nil {
			return nil, fmt.Errorf("read CA file: %w", err)
		}
		pool := x509.NewCertPool()
		pool.AppendCertsFromPEM(caCert)
		tlsCfg.RootCAs = pool
	}
	return tlsCfg, nil
}
