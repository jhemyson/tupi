// Package container is the composition root that wires all dependencies.
package container

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"

	"github.com/jhemyson/emv-processor/config"
	"github.com/jhemyson/emv-processor/internal/payment/infra"
	"github.com/jhemyson/emv-processor/internal/payment/usecase"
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
	repo, err := infra.NewSQLiteRepository(cfg.DatabasePath)
	if err != nil {
		return nil, fmt.Errorf("create repository: %w", err)
	}

	var tlsConfig *tls.Config
	if cfg.TLSCertFile != "" && cfg.TLSKeyFile != "" {
		tlsConfig, err = buildTLSConfig(cfg.TLSCertFile, cfg.TLSKeyFile, cfg.TLSCAFile)
		if err != nil {
			repo.Close()
			return nil, fmt.Errorf("build TLS config: %w", err)
		}
	}

	codec := iso8583.NewCodec()
	gw := infra.NewGatewayClient(cfg.GatewayAddr, tlsConfig, infra.NewSequentialSTAN(), codec)
	cardReader := infra.NewCardReader()
	panValidator := infra.NewPANValidator()
	expiryValidator := infra.NewExpiryValidator()
	cvmValidator := infra.NewCVMValidator()
	cardValidator := usecase.NewCompositeCardValidator(panValidator, expiryValidator, cvmValidator)

	m := masker.NewMasker()
	logger := observability.NewSlogLogger(cfg.LogLevel)
	tracer := observability.NewNoopTracer()
	metrics := observability.NewNoopMetrics()

	proc := usecase.NewProcessTransactionUseCase(
		cardReader, cardValidator, gw, repo, m,
		logger, tracer, metrics,
		usecase.WithTimeout(cfg.GatewayTimeout),
		usecase.WithMaxRetries(cfg.MaxRetries),
	)

	return &Container{
		Processor: proc,
		closer:    repo.Close,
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
