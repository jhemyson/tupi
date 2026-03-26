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

	"github.com/jhemyson/emv-processor/internal/payment/infra"
	"github.com/jhemyson/emv-processor/pkg/iso8583"
)

func main() {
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
	srv := infra.NewGatewayServer(*addr, tlsConfig, codec)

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
