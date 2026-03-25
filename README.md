# EMV Processor

Processador de transacoes EMV com Clean Architecture modular, implementado em Go.

## Arquitetura

```
app/
├── cmd/                              # Entry points
│   ├── cli/                          # POS Terminal Simulator
│   └── gateway/                      # Mock Acquiring Gateway
├── config/                           # Configuracao via env vars
├── pkg/                              # Pacotes publicos reutilizaveis
│   ├── emv/tlv/                      # Parser BER-TLV
│   ├── encoding/bcd/                 # Codec BCD
│   ├── validator/luhn/               # Algoritmo Luhn
│   ├── masker/                       # Mascaramento PAN (PCI DSS)
│   └── retry/                        # Retry com functional options
├── internal/
│   ├── shared/                       # Cross-cutting (todos os modulos)
│   │   ├── errors/                   # ErrValidation, ErrNotFound
│   │   ├── observability/            # Logger, Tracer, Metrics
│   │   └── database/                 # Helpers SQLite
│   ├── payment/                      # Modulo isolado: Payment Processing
│   │   ├── entity/                   # Modelos + validacao
│   │   ├── usecase/                  # Interfaces + ProcessTransactionUseCase
│   │   ├── infra/                    # Gateway, Repository, CardReader, Validators
│   │   └── fakes/                    # Test doubles
│   └── container/                    # Composition root (DI)
├── go.mod
└── go.sum
```

### Principios

| Principio | Aplicacao |
|---|---|
| **Clean Architecture** | entity → usecase → infra (camadas internas nunca importam externas) |
| **Modular** | Cada modulo (payment/) e autossuficiente e extraivel como microservico |
| **SOLID** | ISP nas interfaces, DI via usecase/interfaces.go, SRP por arquivo |
| **pkg/** | Codigo publico sem deps internas — qualquer projeto pode importar |

### Fluxo de Dependencias

```
pkg/ (zero deps internas)
  ↑
shared/errors + observability + database
  ↑
payment/entity/ (modelos puros)
  ↑
payment/usecase/ (interfaces + orquestracao)
  ↑
payment/infra/ (implementacoes)
  ↑
container/ + cmd/ (wiring)
```

## Stack

- **Go 1.25+** com modules
- **SQLite** via modernc.org/sqlite (pure Go, sem CGO)
- **slog** para logging estruturado (JSON)
- **Docker** multi-stage com scratch images
- **GitHub Actions** para CI

## Como Rodar

### Local

```bash
# Terminal 1: Gateway
cd app && go run ./cmd/gateway/...

# Terminal 2: CLI
cd app && go run ./cmd/cli/...
```

### Docker

```bash
docker-compose -f docker/docker-compose.yml up -d --build
```

### Com mTLS

```bash
./scripts/gen-certs.sh

# Gateway
cd app && go run ./cmd/gateway/... -cert ../certs/server-cert.pem -key ../certs/server-key.pem -ca ../certs/ca-cert.pem

# CLI
cd app && \
TLS_CERT_FILE=../certs/client-cert.pem TLS_KEY_FILE=../certs/client-key.pem TLS_CA_FILE=../certs/ca-cert.pem \
GATEWAY_ADDR=localhost:8583 go run ./cmd/cli/...
```

## Testes

```bash
cd app

# Todos os testes
go test ./... -v -race -cover

# Cobertura
go test ./... -coverprofile=coverage.out
go tool cover -func=coverage.out

# Fuzz (TLV parser)
go test ./pkg/emv/tlv/... -fuzz FuzzTLVParse -fuzztime 30s
```

## Qualidade

```bash
make fmt-check   # Formatacao
make vet         # Go vet
make lint        # golangci-lint (15 linters)
make sec         # gosec
make vuln        # govulncheck
make ci          # Pipeline completo
```

## Configuracao (env vars)

| Variavel | Default | Descricao |
|---|---|---|
| GATEWAY_ADDR | localhost:8583 | Endereco do gateway |
| DATABASE_PATH | transactions.db | Caminho do SQLite |
| GATEWAY_TIMEOUT | 30s | Timeout por tentativa de gateway |
| MAX_RETRIES | 3 | Tentativas de retry |
| LOG_LEVEL | info | Nivel de log |
| TLS_CERT_FILE | - | Certificado TLS |
| TLS_KEY_FILE | - | Chave TLS |
| TLS_CA_FILE | - | CA para verificacao |

## Seguranca

- **PAN mascarado** em TODOS os pontos: logs, banco, stdout, Result
- **SQL injection**: eliminado via queries parametrizadas
- **mTLS**: suportado para comunicacao gateway
- **crypto/rand**: randomizacao segura no mock gateway
- **TLS 1.2+**: versao minima enforced
- **scratch images**: superficie de ataque minima
- **Sem panic()**: todos os erros tratados e propagados

## Decisoes Tecnicas

| Decisao | Razao |
|---|---|
| Clean Architecture modular | Cada modulo extraivel como microservico |
| pkg/ com interfaces locais | Reutilizavel sem deps internas |
| retry com functional options | API limpa: `retry.Do(ctx, fn, retry.WithMaxAttempts(5))` |
| JSON sobre TCP (nao ISO 8583) | Simplicidade para mock |
| modernc.org/sqlite | Pure Go, sem CGO, habilita scratch images |
| Manual DI (sem framework) | Explicito, debuggavel |
| Hand-written fakes | Transparente, sem mock framework |
