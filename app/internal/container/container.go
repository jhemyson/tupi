package container

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"

	"github.com/jhemyson/emv-processor/internal/adapters/gateway"
	"github.com/jhemyson/emv-processor/internal/adapters/masker"
	"github.com/jhemyson/emv-processor/internal/adapters/observability"
	"github.com/jhemyson/emv-processor/internal/adapters/storage"
	"github.com/jhemyson/emv-processor/internal/config"
	"github.com/jhemyson/emv-processor/internal/domain/emv"
	"github.com/jhemyson/emv-processor/internal/domain/transaction"
	"github.com/jhemyson/emv-processor/internal/domain/validator"
	"github.com/jhemyson/emv-processor/internal/ports"
)

// Container holds all wired application dependencies.
type Container struct {
	Processor ports.TransactionProcessor
	closer    func() error
}

// New creates a new Container with all production dependencies wired.
func New(cfg *config.Config) (*Container, error) {
	// Storage
	repo, err := storage.NewSQLiteRepository(cfg.DatabasePath)
	if err != nil {
		return nil, fmt.Errorf("create repository: %w", err)
	}

	// Gateway
	var tlsConfig *tls.Config
	if cfg.TLSCertFile != "" && cfg.TLSKeyFile != "" {
		tlsConfig, err = buildTLSConfig(cfg.TLSCertFile, cfg.TLSKeyFile, cfg.TLSCAFile)
		if err != nil {
			repo.Close()
			return nil, fmt.Errorf("build TLS config: %w", err)
		}
	}
	gw := gateway.NewClient(cfg.GatewayAddr, tlsConfig)

	// Validators
	panValidator := validator.NewPANValidator()
	expiryValidator := validator.NewExpiryValidator()
	cvmValidator := validator.NewCVMValidator()
	cardValidator := transaction.NewCompositeCardValidator(panValidator, expiryValidator, cvmValidator)

	// Domain
	cardReader := emv.NewCardReader()
	panMasker := masker.NewPANMasker()

	// Observability
	logger := observability.NewSlogLogger(cfg.LogLevel)
	tracer := observability.NewNoopTracer()
	metrics := observability.NewNoopMetrics()

	// Processor
	proc := transaction.NewProcessor(
		cardReader,
		cardValidator,
		gw,
		repo,
		panMasker,
		logger,
		tracer,
		metrics,
		transaction.WithTimeout(cfg.GatewayTimeout),
		transaction.WithMaxRetries(cfg.MaxRetries),
	)

	return &Container{
		Processor: proc,
		closer:    repo.Close,
	}, nil
}

// Close releases all resources held by the container.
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
