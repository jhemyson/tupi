#!/usr/bin/env bash
set -euo pipefail

CERT_DIR="certs"
mkdir -p "$CERT_DIR"

echo "Generating CA..."
openssl req -x509 -newkey rsa:2048 -keyout "$CERT_DIR/ca-key.pem" -out "$CERT_DIR/ca-cert.pem" \
  -days 365 -nodes -subj "/CN=EMV-Processor-CA"

echo "Generating server certificate..."
openssl req -newkey rsa:2048 -keyout "$CERT_DIR/server-key.pem" -out "$CERT_DIR/server.csr" \
  -nodes -subj "/CN=gateway"

openssl x509 -req -in "$CERT_DIR/server.csr" -CA "$CERT_DIR/ca-cert.pem" -CAkey "$CERT_DIR/ca-key.pem" \
  -CAcreateserial -out "$CERT_DIR/server-cert.pem" -days 365 \
  -extfile <(printf "subjectAltName=DNS:localhost,DNS:gateway,IP:127.0.0.1")

echo "Generating client certificate..."
openssl req -newkey rsa:2048 -keyout "$CERT_DIR/client-key.pem" -out "$CERT_DIR/client.csr" \
  -nodes -subj "/CN=pos-terminal"

openssl x509 -req -in "$CERT_DIR/client.csr" -CA "$CERT_DIR/ca-cert.pem" -CAkey "$CERT_DIR/ca-key.pem" \
  -CAcreateserial -out "$CERT_DIR/client-cert.pem" -days 365

# Cleanup
rm -f "$CERT_DIR"/*.csr "$CERT_DIR"/*.srl

echo "Certificates generated in $CERT_DIR/"
ls -la "$CERT_DIR/"
