package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jhemyson/emv-processor/config"
	"github.com/jhemyson/emv-processor/internal/payment/infra/gateway"
	"github.com/jhemyson/emv-processor/internal/shared/observability"
	"github.com/jhemyson/emv-processor/pkg/iso8583"
)

func main() {
	cfg := config.Load()
	runtime, err := observability.NewRuntime(context.Background(), observability.RuntimeConfig{
		Enabled:              cfg.ObservabilityEnabled,
		ServiceName:          "emv-gateway",
		ServiceVersion:       cfg.ServiceVersion,
		Environment:          cfg.DeploymentEnvironment,
		OTLPEndpoint:         cfg.OTLPEndpoint,
		MetricExportInterval: cfg.MetricExportInterval,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize observability: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if shutdownErr := runtime.Shutdown(ctx); shutdownErr != nil {
			fmt.Fprintf(os.Stderr, "failed to shutdown observability: %v\n", shutdownErr)
		}
	}()

	addr := flag.String("addr", envOrDefault("GATEWAY_ADDR", ":8583"), "listen address")
	certFile := flag.String("cert", os.Getenv("TLS_CERT_FILE"), "TLS certificate file")
	keyFile := flag.String("key", os.Getenv("TLS_KEY_FILE"), "TLS key file")
	caFile := flag.String("ca", os.Getenv("TLS_CA_FILE"), "CA certificate file for client verification")
	flag.Parse()

	var tlsConfig *tls.Config
	if *certFile != "" && *keyFile != "" {
		cert, err := tls.LoadX509KeyPair(*certFile, *keyFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to load certificate: %v\n", err)
			os.Exit(1)
		}

		tlsConfig = &tls.Config{
			Certificates: []tls.Certificate{cert},
			MinVersion:   tls.VersionTLS12,
		}

		if *caFile != "" {
			caCert, err := os.ReadFile(*caFile)
			if err != nil {
				fmt.Fprintf(os.Stderr, "failed to read CA: %v\n", err)
				os.Exit(1)
			}
			pool := x509.NewCertPool()
			pool.AppendCertsFromPEM(caCert)
			tlsConfig.ClientCAs = pool
			tlsConfig.ClientAuth = tls.RequireAndVerifyClientCert
		}
	}

	codec := iso8583.NewCodec()
	gwTracer := observability.NewOTelTracer("github.com/jhemyson/emv-processor/payment.gateway")
	gwMetrics := observability.NewGatewayMetrics("github.com/jhemyson/emv-processor/payment.gateway")
	srv := gateway.NewServer(
		*addr,
		tlsConfig,
		codec,
		gateway.WithServerTracer(gwTracer),
		gateway.WithServerMetrics(gwMetrics),
	)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	fmt.Printf("Gateway listening on %s\n", *addr)
	if err := srv.Start(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "server error: %v\n", err)
		os.Exit(1)
	}
}

func envOrDefault(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
