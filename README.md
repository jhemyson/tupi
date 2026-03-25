# EMV Processor

Processador de transacoes EMV com arquitetura Clean Architecture (Hexagonal), implementado em Go.

## Arquitetura

```
app/
├── cmd/                    # Entry points
│   ├── cli/                # POS Terminal Simulator
│   └── gateway/            # Mock Acquiring Gateway
├── internal/
│   ├── domain/             # Core business logic (zero deps externas)
│   │   ├── emv/            # BER-TLV parser, Card entity
│   │   ├── transaction/    # Processor (use case), CompositeValidator
│   │   └── validator/      # Luhn, PAN, Expiry, CVM validators
│   ├── ports/              # Interface contracts (SOLID ISP)
│   ├── adapters/           # Infrastructure implementations
│   │   ├── gateway/        # TCP client + mock server
│   │   ├── storage/        # SQLite repository
│   │   ├── masker/         # PAN masking (PCI DSS)
│   │   ├── retry/          # Budget-based retry
│   │   ├── observability/  # Logger, Tracer, Metrics
│   │   └── fakes/          # Hand-written test doubles
│   ├── container/          # Composition root (manual DI)
│   └── config/             # Environment-based configuration
├── go.mod
└── go.sum
```

### Principios SOLID

| Principio | Aplicacao |
|---|---|
| **S** - Single Responsibility | 1 struct = 1 responsabilidade |
| **O** - Open/Closed | Novos adapters sem mudar domain |
| **L** - Liskov Substitution | Fakes substituem adapters reais |
| **I** - Interface Segregation | TransactionWriter separado de TransactionReader |
| **D** - Dependency Inversion | domain/ depende de interfaces (ports/), NUNCA de adapters/ |

### Fluxo de Dependencias

```
cmd/ → container/ → adapters/ → ports/ ← domain/
```

Domain NUNCA importa adapters. As setas apontam para dentro.

## Stack

- **Go 1.22+** com modules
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
# Gerar certificados
./scripts/gen-certs.sh

# Gateway com TLS
cd app && go run ./cmd/gateway/... -cert ../certs/server-cert.pem -key ../certs/server-key.pem -ca ../certs/ca-cert.pem

# CLI com TLS
TLS_CERT_FILE=../certs/client-cert.pem TLS_KEY_FILE=../certs/client-key.pem TLS_CA_FILE=../certs/ca-cert.pem \
GATEWAY_ADDR=localhost:8583 \
cd app && go run ./cmd/cli/...
```

## Testes

```bash
cd app

# Todos os testes
go test ./... -v -race -cover

# Com cobertura
go test ./... -coverprofile=coverage.out
go tool cover -func=coverage.out

# Fuzz (TLV parser)
go test ./internal/domain/emv/... -fuzz FuzzTLVParse -fuzztime 30s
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
| GATEWAY_TIMEOUT | 30s | Timeout por tentativa |
| MAX_RETRIES | 3 | Tentativas de retry |
| LOG_LEVEL | info | Nivel de log (debug/info/warn/error) |
| TLS_CERT_FILE | - | Certificado TLS do cliente |
| TLS_KEY_FILE | - | Chave TLS do cliente |
| TLS_CA_FILE | - | CA para verificacao |

## Seguranca

- **PAN mascarado** em TODOS os pontos: logs, banco, stdout, Result
- **SQL injection**: eliminado via queries parametrizadas
- **mTLS**: suportado para comunicacao gateway
- **crypto/rand**: usado para randomizacao no mock gateway
- **TLS 1.2+**: versao minima enforced
- **scratch images**: superficie de ataque minima no Docker
- **Sem panic()**: todos os erros tratados e propagados

## Decisoes Tecnicas

| Decisao | Razao |
|---|---|
| JSON sobre TCP (nao ISO 8583) | Simplicidade para mock; demonstra o protocolo sem lib externa |
| modernc.org/sqlite | Pure Go, sem CGO, habilita scratch images |
| Manual DI (sem framework) | Explicito, debuggavel, sem magia de reflection |
| Hand-written fakes | Transparente, sem overhead de mock framework |
| Budget-based retry | Limita tempo total, previne cascading delays |
| Functional options | Configuracao flexivel sem telescoping constructors |
