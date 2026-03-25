# Migracao Clean Architecture - Plano de Execucao

## Objetivo

Reconstruir o projeto EMV Processor do zero, feature por feature, seguindo rigorosamente os 4 pilares de qualidade. Cada feature gera um commit atomico na branch main. Todo codigo Go fica dentro de `app/`.

---

# PARTE 1 - REGRAS OBRIGATORIAS

## 1.1 Os 4 Pilares (obrigatorios em TODA feature)

### Pilar 1: Mapeamento de Impacto (ANTES de tocar em codigo)

Documentar ANTES de codar:
- Arquivos envolvidos (lista completa)
- Interfaces/ports afetados
- Estruturas de dados impactadas
- Riscos identificados (seguranca, acoplamento, breaking changes)
- Criterios de aceite claros e verificaveis

**Nao comecar a codar sem ter feito isso.**

### Pilar 2: Divisao em Sub-tarefas (escopo limitado)

- Cada sub-tarefa tem inicio e fim claro
- Cada sub-tarefa e testavel independentemente
- Escopo limitado: maximo 2-3 arquivos por sub-tarefa
- Ordem TDD obrigatoria: RED -> GREEN -> REFACTOR
- Commitar apos cada sub-tarefa concluida

### Pilar 3: Revisao de Diff e Padroes (APOS codar, ANTES de commitar)

Executar TODOS estes checks:
```bash
# A. Escopo controlado
git diff --stat  # APENAS arquivos da tarefa

# B. Padroes Go
gofmt -l .       # codigo formatado
go vet ./...     # sem warnings
go build ./...   # compila

# C. Seguranca
# PAN nunca completo em logs/stdout/banco
# Sem dados sensiveis hardcoded
# Erros wrappados, sem panic()

# D. Interfaces respeitadas
# Structs concretas NAO cruzam fronteiras de pacote
# Toda dependencia via interface (ports)
# Godoc presente em funcoes/tipos publicos novos

# E. Inversao de dependencia
# Toda struct com metodos TEM interface correspondente em ports/
# Compile-time check: var _ ports.Interface = (*Struct)(nil)
```

**Se algum check falhar: corrigir ANTES de commitar.**

### Pilar 4: Validacao Completa com Evidencias (APOS implementar)

```bash
# A. Testes do pacote da tarefa
go test ./[pacote]/... -v -race -cover

# B. Testes do projeto inteiro
go test ./... -race

# C. Cobertura
go test ./[pacote]/... -cover  # deve ser >= 80%
```

Validar obrigatoriamente:
- [ ] Fluxo principal (cenario de sucesso)
- [ ] Cenarios de erro (input invalido, edge cases)
- [ ] Regras de seguranca (PAN mascarado, sem SQL injection)
- [ ] Integracoes (interfaces respeitadas, outros pacotes nao quebraram)
- [ ] Registrar evidencias: output dos testes

**Se algum teste falhar: corrigir e re-executar. Nunca declarar tarefa concluida com teste falhando.**

---

## 1.2 Regra de Inversao de Dependencia

**TODA struct que tenha metodos (alem de getters simples) DEVE ter uma interface correspondente definida em `app/internal/ports/`.**

```go
// ERRADO: struct com comportamento sem interface
type MyService struct { ... }
func (s *MyService) DoSomething() error { ... }

// CERTO: interface em ports/ + compile-time check
// app/internal/ports/service.go
type Service interface {
    DoSomething() error
}

// app/internal/adapters/myservice.go
var _ ports.Service = (*MyService)(nil)
type MyService struct { ... }
func (s *MyService) DoSomething() error { ... }
```

**Excecoes** (nao precisam de interface):
- Structs puramente de dados (DTOs, entities sem comportamento)
- Construtores (New*)
- Funcoes utilitarias puras (ex: ValidateLuhn)

---

## 1.3 Regra de Git

- 1 commit por feature completada (todos os 4 pilares atendidos)
- Conventional Commits: `tipo(escopo): descricao`
- Tipos: feat, fix, refactor, test, docs, chore
- Escopo = pacote Go afetado
- Cada commit DEVE compilar e passar nos testes
- Nunca commitar PAN ou dados sensiveis

---

## 1.4 Regra de TDD

```
1. Escrever teste -> ver falhar (RED)
2. Implementar minimo para passar (GREEN)
3. Refatorar se necessario (REFACTOR)
4. Teste + implementacao no mesmo commit
```

---

## 1.5 SOLID Obrigatorio

Cada feature DEVE respeitar os 5 principios SOLID:

| Principio | Regra no Projeto | Verificacao |
|---|---|---|
| **S - Single Responsibility** | 1 struct = 1 responsabilidade. Se precisa "e" para descrever, refatorar | Cada arquivo tem 1 struct principal |
| **O - Open/Closed** | Novos validators sem mudar Processor (slice de interface). Novos adapters sem mudar domain | Adicionar feature sem alterar codigo existente |
| **L - Liskov Substitution** | FakeGateway substituivel por Client real sem quebrar. Todo fake respeita o contrato da interface | Testes passam com qualquer implementacao |
| **I - Interface Segregation** | Interfaces pequenas e focadas. TransactionWriter separado de TransactionReader. Processor recebe SO o que precisa | Nenhum consumidor depende de metodo que nao usa |
| **D - Dependency Inversion** | domain/ depende de interfaces (ports/), NUNCA de adapters/. Toda struct com metodos tem interface | `go build` falha se domain importar adapter |

**Regra de ouro:** `app/internal/domain/` NUNCA importa `app/internal/adapters/`. As setas de dependencia SEMPRE apontam para dentro (para o dominio).

**Fluxo de dependencias:**
```
cmd/ → container/ → domain/ ← ports/ ← adapters/
                       ↑                    ↑
                       └── depende de ───────┘
                           (interfaces)
```

---

## 1.6 Documentacao de Erros

Todo erro cometido durante a implementacao DEVE ser documentado em `ERROS_APRENDIDOS.md` no formato:

```markdown
### [DATA] - Descricao curta do erro
**Tarefa**: T[numero]
**O que aconteceu**: Descricao do problema
**Por que aconteceu**: Causa raiz
**Como corrigiu**: Solucao aplicada
**Como evitar no futuro**: Regra para prevencao
```

Isso garante que o mesmo erro NUNCA se repita.

---

## 1.7 Padroes Go Obrigatorios

- `context.Context` como primeiro parametro em funcoes publicas
- Error wrapping: `fmt.Errorf("contexto: %w", err)`
- Sentinel errors por dominio wrappando `domain.ErrValidation`
- Godoc em todos os tipos e funcoes publicos
- Campos unexported com getters quando necessario
- Functional options para construtores complexos
- Sem `panic()` em codigo de producao

---

# PARTE 2 - ESTRUTURA ALVO

```
teste-tupi/
├── app/                              # Todo codigo Go aqui
│   ├── cmd/
│   │   ├── cli/
│   │   │   ├── main.go              # Entry point POS simulator
│   │   │   └── dto/
│   │   │       ├── input.go         # DTO entrada + Validate()
│   │   │       ├── input_test.go
│   │   │       ├── output.go        # DTO saida
│   │   │       └── output_test.go
│   │   └── gateway/
│   │       └── main.go              # Entry point mock gateway
│   ├── internal/
│   │   ├── domain/                   # CORE - Zero deps externas
│   │   │   ├── errors.go            # ErrValidation, ErrNotFound
│   │   │   ├── doc.go
│   │   │   ├── emv/
│   │   │   │   ├── tlv.go           # Parser BER-TLV
│   │   │   │   ├── tlv_test.go
│   │   │   │   ├── card.go          # Entidade Card + CardReader
│   │   │   │   ├── card_test.go
│   │   │   │   ├── errors.go
│   │   │   │   └── doc.go
│   │   │   ├── transaction/
│   │   │   │   ├── processor.go     # Use case orquestrador
│   │   │   │   ├── processor_test.go
│   │   │   │   ├── composite_validator.go
│   │   │   │   ├── entity.go        # Result
│   │   │   │   ├── errors.go
│   │   │   │   └── doc.go
│   │   │   └── validator/
│   │   │       ├── luhn.go          # Algoritmo Luhn
│   │   │       ├── luhn_test.go
│   │   │       ├── pan.go           # PAN + BCD
│   │   │       ├── pan_test.go
│   │   │       ├── expiry.go
│   │   │       ├── expiry_test.go
│   │   │       ├── cvm.go
│   │   │       ├── cvm_test.go
│   │   │       ├── errors.go
│   │   │       └── doc.go
│   │   ├── ports/                    # Interfaces (contratos)
│   │   │   ├── tlv.go
│   │   │   ├── card.go
│   │   │   ├── validator.go
│   │   │   ├── gateway.go
│   │   │   ├── repository.go
│   │   │   ├── observability.go
│   │   │   ├── masker.go
│   │   │   ├── bcd.go
│   │   │   ├── processor.go
│   │   │   ├── validation.go        # Self-validating models
│   │   │   └── doc.go
│   │   ├── adapters/                 # Implementacoes
│   │   │   ├── gateway/
│   │   │   │   ├── client.go
│   │   │   │   ├── client_test.go
│   │   │   │   └── server.go
│   │   │   ├── storage/
│   │   │   │   ├── repository.go
│   │   │   │   ├── repository_test.go
│   │   │   │   ├── db.go            # sqlc
│   │   │   │   ├── models.go        # sqlc
│   │   │   │   ├── transactions.sql.go  # sqlc
│   │   │   │   ├── queries/
│   │   │   │   │   └── transactions.sql
│   │   │   │   └── schema/
│   │   │   │       └── migrations.sql
│   │   │   ├── masker/
│   │   │   │   ├── masker.go
│   │   │   │   ├── masker_test.go
│   │   │   │   └── doc.go
│   │   │   ├── retry/
│   │   │   │   ├── retry.go
│   │   │   │   ├── retry_test.go
│   │   │   │   └── doc.go
│   │   │   ├── observability/
│   │   │   │   ├── logger.go
│   │   │   │   ├── logger_test.go
│   │   │   │   ├── tracer.go
│   │   │   │   ├── metrics.go
│   │   │   │   └── doc.go
│   │   │   └── fakes/               # Test doubles
│   │   │       ├── fake_gateway.go
│   │   │       ├── fake_repository.go
│   │   │       └── fake_observability.go
│   │   ├── container/
│   │   │   └── container.go         # Composition root (DI)
│   │   └── config/
│   │       ├── config.go
│   │       └── config_test.go
│   ├── go.mod
│   ├── go.sum
│   └── sqlc.yaml
├── docs/
│   └── MIGRACAO_CLEAN_ARCH.md       # Este documento
├── docker/
│   ├── Dockerfile
│   ├── docker-compose.yml
│   ├── prometheus/
│   │   └── prometheus.yml
│   └── grafana/
│       └── dashboards/
│           └── emv-transactions.json
├── scripts/
│   └── gen-certs.sh
├── .github/
│   └── workflows/
│       └── ci.yml
├── .devcontainer/
│   ├── devcontainer.json
│   └── docker-compose.yml
├── .golangci.yml
├── .gitignore
├── Makefile
├── sonar-project.properties
└── README.md
```

---

# PARTE 3 - FEATURES

---

## T01: Setup do Projeto

### Pilar 1: Mapeamento de Impacto

**Arquivos envolvidos:**
- `app/go.mod`
- `app/cmd/cli/main.go` (placeholder)
- `app/cmd/gateway/main.go` (placeholder)
- `.gitignore`
- `Makefile`
- `.golangci.yml`
- `sonar-project.properties`
- `.github/workflows/ci.yml`
- `.devcontainer/devcontainer.json`
- `.devcontainer/docker-compose.yml`
- `docker/Dockerfile`
- `docker/docker-compose.yml`
- `scripts/gen-certs.sh`

**Interfaces/ports afetados:** Nenhum (setup inicial)

**Dados impactados:** Nenhum

**Riscos:**
- Module path errado impede imports futuros
- .gitignore incompleto pode commitar certs ou .env
- Dockerfile mal configurado bloqueia CI

**Criterios de aceite:**
- [ ] `cd app && go build ./cmd/...` compila sem erro
- [ ] Estrutura de diretorios completa criada
- [ ] `.gitignore` inclui: certs/, *.db, binarios, vendor/, .env, coverage.out
- [ ] `Makefile` com targets basicos: build, test, lint, vet, fmt-check
- [ ] `.golangci.yml` com linters configurados
- [ ] CI pipeline basico funcional
- [ ] DevContainer configurado
- [ ] Dockerfile multi-stage (dev, builder, cli, gateway)
- [ ] `scripts/gen-certs.sh` gera CA + server + client certs

### Pilar 2: Sub-tarefas

1. **T01.1** - Inicializar modulo Go
   - Criar `app/go.mod` com module path
   - Criar `app/cmd/cli/main.go` e `app/cmd/gateway/main.go` minimos (package main + func main vazio)
   - **Fim:** `cd app && go build ./cmd/...` compila

2. **T01.2** - Configurar tooling
   - `.gitignore`, `.golangci.yml`, `sonar-project.properties`
   - `Makefile` com targets
   - **Fim:** `make fmt-check && make vet` passam

3. **T01.3** - Configurar infra
   - `docker/Dockerfile` multi-stage
   - `docker/docker-compose.yml`
   - `.devcontainer/*`
   - `scripts/gen-certs.sh`
   - `.github/workflows/ci.yml`
   - **Fim:** `docker build` funciona, CI pipeline definido

### Pilar 3: Checklist de Revisao

- [ ] `git diff --stat` mostra APENAS arquivos de setup
- [ ] Nenhum codigo de negocio incluido
- [ ] `gofmt -l app/` limpo
- [ ] `cd app && go vet ./...` limpo
- [ ] `cd app && go build ./cmd/...` compila
- [ ] `.gitignore` cobre todos os artefatos sensiveis
- [ ] Nenhum certificado ou dado sensivel commitado

### Pilar 4: Validacao com Evidencias

```bash
# Compilacao
cd app && go build ./cmd/cli/... && go build ./cmd/gateway/...

# Tooling
make fmt-check
make vet

# Docker
docker build -f docker/Dockerfile --target builder app/

# Verificar .gitignore
git status  # nenhum arquivo sensivel listado
```

- [ ] Build OK
- [ ] Tooling OK
- [ ] Docker build OK
- [ ] Nenhum arquivo sensivel rastreado

---

## T02: Ports (Interfaces) + Erros de Dominio

### Pilar 1: Mapeamento de Impacto

**Arquivos envolvidos:**
- `app/internal/ports/tlv.go`
- `app/internal/ports/card.go`
- `app/internal/ports/validator.go`
- `app/internal/ports/gateway.go`
- `app/internal/ports/repository.go`
- `app/internal/ports/observability.go`
- `app/internal/ports/masker.go`
- `app/internal/ports/bcd.go`
- `app/internal/ports/processor.go`
- `app/internal/ports/validation.go`
- `app/internal/ports/validation_test.go`
- `app/internal/ports/doc.go`
- `app/internal/domain/errors.go`
- `app/internal/domain/doc.go`
- `app/internal/domain/emv/errors.go`
- `app/internal/domain/validator/errors.go`
- `app/internal/domain/transaction/errors.go`

**Interfaces/ports afetados:** TODOS (esta feature os define)

**Dados impactados:**
- `CardData` struct (PAN, ExpiryDate, CVMResults)
- `AuthRequest` / `AuthResponse` structs
- `TransactionRecord` struct
- `TransactionResult` struct
- `TLVElement` struct

**Riscos:**
- Interface mal desenhada forca refatoracao em cascata
- Falta de ISP cria acoplamento desnecessario
- DTOs sem Validate() permitem dados invalidos cruzarem fronteira

**Criterios de aceite:**
- [ ] Todas as interfaces definidas com godoc
- [ ] ISP aplicado: TransactionWriter separado de TransactionReader
- [ ] Self-validating models: Validate() em CardData, AuthRequest, AuthResponse, TransactionRecord, TransactionResult, TLVElement
- [ ] Testes de Validate() para todos os models
- [ ] Sentinel errors definidos: ErrValidation, ErrNotFound, ErrMalformedTLV, ErrInvalidTag, ErrInvalidPAN, ErrLuhnFailed, ErrExpiredCard, ErrUnsupportedCVM, ErrGatewayTimeout, ErrGatewayUnavailable, ErrTransactionFailed
- [ ] Erros de validacao wrappam domain.ErrValidation
- [ ] context.Context como primeiro parametro em toda interface
- [ ] `cd app && go build ./...` compila
- [ ] AuthRequest.Validate() exige asteriscos no MaskedPAN (previne PAN completo)
- [ ] TransactionRecord.Validate() exige asteriscos no MaskedPAN

### Pilar 2: Sub-tarefas

1. **T02.1** - Erros de dominio
   - `app/internal/domain/errors.go` (ErrValidation, ErrNotFound)
   - `app/internal/domain/doc.go`
   - **Fim:** Compila

2. **T02.2** - Erros por sub-dominio
   - `app/internal/domain/emv/errors.go`
   - `app/internal/domain/validator/errors.go`
   - `app/internal/domain/transaction/errors.go`
   - **Fim:** Compila, erros wrappam domain.ErrValidation

3. **T02.3** - Interfaces core
   - `app/internal/ports/tlv.go` (TLVParser, TLVElement)
   - `app/internal/ports/bcd.go` (BCDDecoder)
   - `app/internal/ports/card.go` (CardReader, CardData)
   - `app/internal/ports/validator.go` (PANValidator, ExpiryValidator, CVMValidator, CardValidator)
   - `app/internal/ports/masker.go` (PANMasker)
   - **Fim:** Compila, godoc presente

4. **T02.4** - Interfaces infra
   - `app/internal/ports/gateway.go` (Gateway, AuthRequest, AuthResponse)
   - `app/internal/ports/repository.go` (TransactionWriter, TransactionReader, TransactionRepository, TransactionRecord)
   - `app/internal/ports/observability.go` (Logger, Tracer, Span, MetricsRecorder)
   - `app/internal/ports/processor.go` (TransactionProcessor, TransactionResult)
   - **Fim:** Compila, ISP verificavel

5. **T02.5** - Self-validating models + testes
   - `app/internal/ports/validation.go` (Validate() em todos os DTOs)
   - `app/internal/ports/validation_test.go`
   - `app/internal/ports/doc.go`
   - **Fim:** Testes passam, cobertura >= 80%

### Pilar 3: Checklist de Revisao

- [ ] `git diff --stat` mostra APENAS arquivos de ports/ e domain/errors
- [ ] Nenhuma implementacao concreta (so interfaces e structs de dados)
- [ ] Todas as interfaces tem godoc
- [ ] context.Context e primeiro parametro em toda funcao de interface
- [ ] ISP: TransactionWriter != TransactionReader
- [ ] Erros de dominio wrappam ErrValidation com fmt.Errorf + %w
- [ ] Nenhum import de adapters/ em ports/ ou domain/
- [ ] `gofmt -l app/` limpo
- [ ] `cd app && go vet ./...` limpo

### Pilar 4: Validacao com Evidencias

```bash
cd app

# Build
go build ./...

# Testes de validation
go test ./internal/ports/... -v -race -cover

# Verificar que erros wrappam corretamente
# Em codigo: errors.Is(ErrInvalidPAN, domain.ErrValidation) == true
```

- [ ] Build OK
- [ ] Testes de Validate() passam
- [ ] AuthRequest.Validate() rejeita PAN sem asteriscos
- [ ] TransactionRecord.Validate() rejeita PAN sem asteriscos
- [ ] errors.Is(ErrInvalidPAN, domain.ErrValidation) == true
- [ ] errors.Is(ErrExpiredCard, domain.ErrValidation) == true
- [ ] errors.Is(ErrUnsupportedCVM, domain.ErrValidation) == true
- [ ] Cobertura ports/ >= 80%

---

## T03: Parser BER-TLV (TDD)

### Pilar 1: Mapeamento de Impacto

**Arquivos envolvidos:**
- `app/internal/domain/emv/tlv.go`
- `app/internal/domain/emv/tlv_test.go`
- `app/internal/domain/emv/doc.go`

**Interfaces/ports afetados:**
- Implementa `ports.TLVParser` (Parse, Encode)

**Dados impactados:**
- Consome/produz `ports.TLVElement` (Tag []byte, Value []byte)

**Riscos:**
- Parser incorreto causa falha silenciosa na leitura de cartao
- Falta de validacao de length pode causar out-of-bounds
- Long-form length nao suportado (decisao de escopo)

**Criterios de aceite:**
- [ ] Decodifica tags de 1 byte (5A)
- [ ] Decodifica tags de 2 bytes (5F24, 9F34)
- [ ] Decodifica length short form (< 128)
- [ ] Decodifica multiplos TLVs concatenados
- [ ] Retorna ErrMalformedTLV para dados malformados
- [ ] Encode serializa TLVElements de volta para bytes
- [ ] Roundtrip: Encode(Parse(data)) == data
- [ ] Fuzz test sem panic em inputs aleatorios
- [ ] Compile-time check: var _ ports.TLVParser = (*TLVParserImpl)(nil)
- [ ] Cobertura >= 90%

### Pilar 2: Sub-tarefas

1. **T03.1** - Testes do parser (RED)
   - `app/internal/domain/emv/tlv_test.go`
   - Testes: tag 1 byte, tag 2 bytes, multiplos TLVs, malformados, roundtrip
   - **Fim:** Testes escritos, todos FALHAM (RED)

2. **T03.2** - Implementacao do parser (GREEN)
   - `app/internal/domain/emv/tlv.go`
   - Struct TLVParserImpl + compile-time check
   - Parse() e Encode()
   - **Fim:** Todos os testes passam (GREEN)

3. **T03.3** - Fuzz test + doc
   - Adicionar FuzzTLVParse em tlv_test.go
   - `app/internal/domain/emv/doc.go`
   - **Fim:** Fuzz roda sem panic, godoc presente

### Pilar 3: Checklist de Revisao

- [ ] `git diff --stat` mostra APENAS arquivos em domain/emv/
- [ ] Implementa ports.TLVParser (compile-time check presente)
- [ ] Nao importa nenhum pacote de adapters/
- [ ] Erros retornados sao ErrMalformedTLV (definido em T02)
- [ ] Godoc em TLVParserImpl, Parse, Encode
- [ ] `gofmt -l app/` limpo
- [ ] `cd app && go vet ./...` limpo

### Pilar 4: Validacao com Evidencias

```bash
cd app

# Testes unitarios
go test ./internal/domain/emv/... -run TLV -v -race -cover

# Fuzz (30 segundos)
go test ./internal/domain/emv/... -fuzz FuzzTLVParse -fuzztime 30s

# Projeto inteiro
go test ./... -race
```

- [ ] Parse tag 1 byte (5A) OK
- [ ] Parse tag 2 bytes (5F24, 9F34) OK
- [ ] Parse multiplos TLVs concatenados OK
- [ ] Parse length > dados disponiveis retorna erro
- [ ] Parse tag incompleta retorna erro
- [ ] Roundtrip Encode(Parse(data)) == data
- [ ] Fuzz: 30s sem panic
- [ ] Cobertura >= 90%
- [ ] Projeto inteiro compila e testa OK

---

## T04: Algoritmo de Luhn (TDD)

### Pilar 1: Mapeamento de Impacto

**Arquivos envolvidos:**
- `app/internal/domain/validator/luhn.go`
- `app/internal/domain/validator/luhn_test.go`

**Interfaces/ports afetados:** Nenhum (funcao utilitaria pura, sem interface)

**Dados impactados:** Nenhum (recebe string, retorna bool)

**Riscos:**
- Algoritmo errado valida PANs invalidos (risco de seguranca)
- Nao tratar caracteres nao-numericos causa panic

**Criterios de aceite:**
- [ ] ValidateLuhn("4111111111111111") == true (Visa)
- [ ] ValidateLuhn("5500000000000004") == true (Mastercard)
- [ ] ValidateLuhn("340000000000009") == true (Amex)
- [ ] ValidateLuhn("4111111111111112") == false (checksum errado)
- [ ] ValidateLuhn("") == false
- [ ] ValidateLuhn("abc") == false
- [ ] ValidateLuhn("0") == false

### Pilar 2: Sub-tarefas

1. **T04.1** - Testes table-driven (RED)
   - `app/internal/domain/validator/luhn_test.go`
   - **Fim:** Testes escritos, FALHAM

2. **T04.2** - Implementacao (GREEN)
   - `app/internal/domain/validator/luhn.go`
   - **Fim:** Testes passam

### Pilar 3: Checklist de Revisao

- [ ] `git diff --stat` mostra APENAS luhn.go e luhn_test.go
- [ ] Funcao pura, sem side effects
- [ ] Nao importa pacotes externos
- [ ] Godoc em ValidateLuhn
- [ ] Trata empty string e caracteres invalidos sem panic

### Pilar 4: Validacao com Evidencias

```bash
cd app
go test ./internal/domain/validator/... -run Luhn -v -race -cover
go test ./... -race
```

- [ ] Visa, Mastercard, Amex validam corretamente
- [ ] Checksum errado retorna false
- [ ] Empty e nao-numerico retornam false
- [ ] Cobertura >= 95%
- [ ] Projeto inteiro OK

---

## T05: Validador PAN + BCD Decode (TDD)

### Pilar 1: Mapeamento de Impacto

**Arquivos envolvidos:**
- `app/internal/domain/validator/pan.go`
- `app/internal/domain/validator/pan_test.go`

**Interfaces/ports afetados:**
- Implementa `ports.PANValidator` (Validate)
- Implementa `ports.BCDDecoder` (Decode)

**Dados impactados:**
- Recebe PAN string (13-19 digitos)
- BCD bytes -> string de digitos

**Riscos:**
- BCD decode incorreto causa PAN invalido
- Padding 0xF nao tratado corrompe PAN

**Criterios de aceite:**
- [ ] BCDDecoder converte bytes BCD para string de digitos
- [ ] BCDDecoder trata padding 0xF (trailing)
- [ ] PANValidator aceita PAN 13-19 digitos com Luhn valido
- [ ] PANValidator rejeita PAN < 13 digitos (ErrInvalidPAN)
- [ ] PANValidator rejeita PAN > 19 digitos (ErrInvalidPAN)
- [ ] PANValidator rejeita PAN com Luhn invalido (ErrLuhnFailed)
- [ ] PANValidator rejeita PAN vazio
- [ ] PANValidator rejeita PAN com caracteres nao-numericos
- [ ] Compile-time checks para ambas interfaces
- [ ] Cobertura >= 90%

### Pilar 2: Sub-tarefas

1. **T05.1** - Testes BCD + PAN (RED)
   - Testes table-driven para BCDDecoder e PANValidator
   - **Fim:** Testes escritos, FALHAM

2. **T05.2** - BCDDecoder (GREEN parcial)
   - Implementar BCDDecoderImpl
   - **Fim:** Testes BCD passam

3. **T05.3** - PANValidator (GREEN completo)
   - Implementar PANValidatorImpl (usa ValidateLuhn de T04)
   - **Fim:** Todos os testes passam

### Pilar 3: Checklist de Revisao

- [ ] `git diff --stat` mostra APENAS pan.go e pan_test.go
- [ ] Implementa ports.BCDDecoder e ports.PANValidator
- [ ] Compile-time checks presentes
- [ ] Erros retornados sao ErrInvalidPAN ou ErrLuhnFailed
- [ ] Usa ValidateLuhn() de T04 (reutiliza, nao duplica)
- [ ] Godoc em tipos e metodos publicos

### Pilar 4: Validacao com Evidencias

```bash
cd app
go test ./internal/domain/validator/... -run "PAN|BCD" -v -race -cover
go test ./... -race
```

- [ ] BCD decode com padding OK
- [ ] BCD decode sem padding OK
- [ ] PAN valido aceito
- [ ] PAN curto rejeitado com ErrInvalidPAN
- [ ] PAN longo rejeitado com ErrInvalidPAN
- [ ] PAN Luhn invalido rejeitado com ErrLuhnFailed
- [ ] Cobertura >= 90%
- [ ] Projeto inteiro OK

---

## T06: Validador Expiry (TDD)

### Pilar 1: Mapeamento de Impacto

**Arquivos envolvidos:**
- `app/internal/domain/validator/expiry.go`
- `app/internal/domain/validator/expiry_test.go`

**Interfaces/ports afetados:**
- Implementa `ports.ExpiryValidator` (Validate)

**Dados impactados:**
- Recebe time.Time (data de validade)

**Riscos:**
- Logica de comparacao por mes errada rejeita cartao valido no ultimo dia do mes
- Timezone causa falsos positivos/negativos

**Criterios de aceite:**
- [ ] Aceita data futura
- [ ] Rejeita data passada (ErrExpiredCard)
- [ ] Aceita data = mes atual (cartao valido durante todo o mes)
- [ ] DecodeExpiryDate converte BCD YYMMDD para time.Time
- [ ] DecodeExpiryDate rejeita mes invalido (>12, 0)
- [ ] DecodeExpiryDate rejeita dia invalido (>31, 0)
- [ ] DecodeExpiryDate rejeita length != 3 bytes
- [ ] Compile-time check presente
- [ ] Cobertura >= 90%

### Pilar 2: Sub-tarefas

1. **T06.1** - Testes (RED)
   - Testes table-driven para ExpiryValidator e DecodeExpiryDate
   - **Fim:** FALHAM

2. **T06.2** - Implementacao (GREEN)
   - ExpiryValidatorImpl + DecodeExpiryDate
   - **Fim:** Passam

### Pilar 3: Checklist de Revisao

- [ ] `git diff --stat` mostra APENAS expiry.go e expiry_test.go
- [ ] Implementa ports.ExpiryValidator
- [ ] Compile-time check presente
- [ ] Erro retornado e ErrExpiredCard
- [ ] Comparacao por mes (nao por dia exato)

### Pilar 4: Validacao com Evidencias

```bash
cd app
go test ./internal/domain/validator/... -run Expiry -v -race -cover
go test ./... -race
```

- [ ] Data futura aceita
- [ ] Data passada rejeitada
- [ ] Mes atual aceito
- [ ] BCD invalido rejeitado
- [ ] Cobertura >= 90%
- [ ] Projeto inteiro OK

---

## T07: Validador CVM (TDD)

### Pilar 1: Mapeamento de Impacto

**Arquivos envolvidos:**
- `app/internal/domain/validator/cvm.go`
- `app/internal/domain/validator/cvm_test.go`
- `app/internal/domain/validator/doc.go`

**Interfaces/ports afetados:**
- Implementa `ports.CVMValidator` (Validate)

**Dados impactados:**
- Recebe [3]byte (CVM Results: metodo, condicao, resultado)

**Riscos:**
- Metodo nao reconhecido aceito silenciosamente permite transacao invalida

**Criterios de aceite:**
- [ ] Aceita metodos suportados: 0x01, 0x02, 0x03, 0x04, 0x05, 0x1E, 0x1F
- [ ] Rejeita metodos nao reconhecidos: 0x00, 0xFF, 0x20 (ErrUnsupportedCVM)
- [ ] Constantes exportadas para cada metodo CVM
- [ ] Constantes exportadas para resultados CVM (Unknown, Failed, Successful)
- [ ] Compile-time check presente
- [ ] Cobertura >= 95%

### Pilar 2: Sub-tarefas

1. **T07.1** - Testes (RED)
   - Testes table-driven para todos os metodos
   - **Fim:** FALHAM

2. **T07.2** - Implementacao (GREEN)
   - CVMValidatorImpl + constantes
   - **Fim:** Passam

3. **T07.3** - Doc
   - `app/internal/domain/validator/doc.go`
   - **Fim:** Godoc do pacote validator

### Pilar 3: Checklist de Revisao

- [ ] `git diff --stat` mostra APENAS cvm.go, cvm_test.go, doc.go
- [ ] Implementa ports.CVMValidator
- [ ] Compile-time check presente
- [ ] Constantes com nomes claros e godoc
- [ ] Erro retornado e ErrUnsupportedCVM

### Pilar 4: Validacao com Evidencias

```bash
cd app
go test ./internal/domain/validator/... -run CVM -v -race -cover
go test ./... -race
```

- [ ] Todos os 7 metodos suportados aceitos
- [ ] Metodos invalidos rejeitados
- [ ] Cobertura >= 95%
- [ ] Projeto inteiro OK

---

## T08: Entidade Card + CardReader (TDD)

### Pilar 1: Mapeamento de Impacto

**Arquivos envolvidos:**
- `app/internal/domain/emv/card.go`
- `app/internal/domain/emv/card_test.go`

**Interfaces/ports afetados:**
- Implementa `ports.CardReader` (ReadCard)

**Dados impactados:**
- Card struct (PAN, ExpiryDate, CVMResults)
- Produz ports.CardData
- Consome TLV bytes (tags 5A, 5F24, 9F34)

**Riscos:**
- BCD encoding errado no PAN gera dados invalidos
- Tag ausente no TLV causa panic se nao tratado
- Expiry BCD decode com mes/dia invalido

**Criterios de aceite:**
- [ ] NewDefaultCard() cria cartao Visa valido (4111111111111111)
- [ ] NewCard() cria cartao com dados customizados
- [ ] TLVData() gera bytes TLV com tags 5A, 5F24, 9F34
- [ ] ReadCard() extrai CardData de bytes TLV
- [ ] ReadCard() retorna erro se tag obrigatoria ausente
- [ ] PAN do default card passa no Luhn
- [ ] Expiry do default card e futuro
- [ ] panToBCD() e expiryToBCD() codificam corretamente
- [ ] Compile-time check: var _ ports.CardReader = (*CardReaderImpl)(nil)
- [ ] Cobertura >= 90%

### Pilar 2: Sub-tarefas

1. **T08.1** - Testes Card + CardReader (RED)
   - Testes para NewDefaultCard, NewCard, TLVData, ReadCard
   - **Fim:** FALHAM

2. **T08.2** - Card entity (GREEN parcial)
   - Struct Card, NewDefaultCard, NewCard, getters, TLVData
   - Helpers: panToBCD, expiryToBCD, bcdToString, bcdToExpiry
   - **Fim:** Testes de Card passam

3. **T08.3** - CardReader (GREEN completo)
   - CardReaderImpl + ReadCard (usa TLVParser de T03)
   - **Fim:** Todos passam

### Pilar 3: Checklist de Revisao

- [ ] `git diff --stat` mostra APENAS card.go e card_test.go
- [ ] Implementa ports.CardReader
- [ ] Compile-time check presente
- [ ] Campos de Card sao unexported (encapsulamento)
- [ ] ReadCard valida presenca de tags obrigatorias
- [ ] Nao importa adapters/

### Pilar 4: Validacao com Evidencias

```bash
cd app
go test ./internal/domain/emv/... -run Card -v -race -cover
go test ./... -race
```

- [ ] DefaultCard PAN valido (Luhn OK)
- [ ] DefaultCard expiry futuro
- [ ] TLVData contem tags 5A, 5F24, 9F34
- [ ] ReadCard extrai PAN, expiry, CVM corretamente
- [ ] ReadCard rejeita TLV sem tag obrigatoria
- [ ] Cobertura >= 90%
- [ ] Projeto inteiro OK

---

## T09: PAN Masker (TDD)

### Pilar 1: Mapeamento de Impacto

**Arquivos envolvidos:**
- `app/internal/adapters/masker/masker.go`
- `app/internal/adapters/masker/masker_test.go`
- `app/internal/adapters/masker/doc.go`

**Interfaces/ports afetados:**
- Implementa `ports.PANMasker` (Mask)

**Dados impactados:**
- Recebe PAN string completo, retorna mascarado (first 6 + last 4)

**Riscos:**
- Mascaramento incorreto expoe PAN completo (violacao PCI DSS)
- PAN curto (< 10 chars) causa index out of range

**Criterios de aceite:**
- [ ] Mask("4111111111111111") == "411111******1111"
- [ ] Mask("") == ""
- [ ] PAN curto (< 10): totalmente mascarado
- [ ] Resultado SEMPRE contem asteriscos (exceto vazio)
- [ ] Compile-time check presente
- [ ] Cobertura == 100%

### Pilar 2: Sub-tarefas

1. **T09.1** - Testes (RED)
2. **T09.2** - Implementacao (GREEN) + doc.go

### Pilar 3: Checklist de Revisao

- [ ] `git diff --stat` mostra APENAS masker/
- [ ] Implementa ports.PANMasker
- [ ] PAN completo NUNCA retornado (verificar todos os paths)
- [ ] Sem panic em edge cases

### Pilar 4: Validacao com Evidencias

```bash
cd app
go test ./internal/adapters/masker/... -v -race -cover
go test ./... -race
```

- [ ] PAN 16 digitos mascarado corretamente
- [ ] PAN vazio retorna vazio
- [ ] PAN curto totalmente mascarado
- [ ] Cobertura == 100%
- [ ] Projeto inteiro OK

---

## T10: Fakes (Test Doubles)

### Pilar 1: Mapeamento de Impacto

**Arquivos envolvidos:**
- `app/internal/adapters/fakes/fake_gateway.go`
- `app/internal/adapters/fakes/fake_repository.go`
- `app/internal/adapters/fakes/fake_observability.go`

**Interfaces/ports afetados:**
- FakeGateway implementa `ports.Gateway`
- FakeRepository implementa `ports.TransactionRepository`
- FakeLogger implementa `ports.Logger`
- FakeTracer implementa `ports.Tracer`
- FakeSpan implementa `ports.Span`
- FakeMetrics implementa `ports.MetricsRecorder`

**Riscos:**
- Fake nao respeita contrato da interface (viola LSP)
- Race condition em testes paralelos se fakes nao sao thread-safe

**Criterios de aceite:**
- [ ] Cada fake implementa exatamente a interface correspondente
- [ ] FakeGateway: AlwaysApprove, SimulateTimeout configuraveis
- [ ] FakeGateway: registra chamadas em Calls []AuthRequest
- [ ] FakeRepository: in-memory com map[string]TransactionRecord
- [ ] FakeRepository: retorna domain.ErrNotFound quando ID nao existe
- [ ] Todos thread-safe (sync.Mutex ou sync.RWMutex)
- [ ] Compile-time checks para todos os fakes
- [ ] `cd app && go build ./...` compila

### Pilar 2: Sub-tarefas

1. **T10.1** - FakeGateway
2. **T10.2** - FakeRepository
3. **T10.3** - FakeObservability (Logger, Tracer, Span, Metrics)

### Pilar 3: Checklist de Revisao

- [ ] `git diff --stat` mostra APENAS fakes/
- [ ] Compile-time checks para TODOS os fakes
- [ ] Thread-safe: mutex em toda operacao de leitura/escrita
- [ ] FakeRepository retorna ErrNotFound (nao nil)
- [ ] Nenhum fake importa implementacao real

### Pilar 4: Validacao com Evidencias

```bash
cd app
go build ./...
go vet ./...
```

- [ ] Compila sem erro
- [ ] Vet limpo
- [ ] Cada fake satisfaz sua interface (compile-time check)

---

## T11: Observability Adapters

### Pilar 1: Mapeamento de Impacto

**Arquivos envolvidos:**
- `app/internal/adapters/observability/logger.go`
- `app/internal/adapters/observability/logger_test.go`
- `app/internal/adapters/observability/tracer.go`
- `app/internal/adapters/observability/metrics.go`
- `app/internal/adapters/observability/doc.go`

**Interfaces/ports afetados:**
- SlogLogger implementa `ports.Logger`
- NoopTracer implementa `ports.Tracer`
- noopSpan implementa `ports.Span`
- NoopMetrics implementa `ports.MetricsRecorder`

**Dados impactados:** Nenhum (side effects: logs, traces, metricas)

**Riscos:**
- Logger expoe PAN completo se chamado incorretamente (responsabilidade do chamador)
- NoopTracer mascara bugs de tracing em testes

**Criterios de aceite:**
- [ ] SlogLogger usa slog stdlib com handler JSON
- [ ] SlogLogger suporta niveis: debug, info, warn, error
- [ ] NoopTracer retorna context valido e Span funcional (no-op)
- [ ] NoopMetrics aceita chamadas sem erro
- [ ] Compile-time checks para todos
- [ ] Testes para SlogLogger (verifica output JSON)
- [ ] Cobertura logger >= 80%

### Pilar 2: Sub-tarefas

1. **T11.1** - SlogLogger + testes
2. **T11.2** - NoopTracer + NoopMetrics
3. **T11.3** - doc.go

### Pilar 3: Checklist de Revisao

- [ ] `git diff --stat` mostra APENAS observability/
- [ ] Compile-time checks presentes
- [ ] SlogLogger usa slog.New com JSONHandler
- [ ] context.Context passado em todos os metodos

### Pilar 4: Validacao com Evidencias

```bash
cd app
go test ./internal/adapters/observability/... -v -race -cover
go test ./... -race
```

- [ ] Logger produz JSON estruturado
- [ ] Tracer nao causa panic
- [ ] Metrics nao causa panic
- [ ] Cobertura >= 60% (aceitavel para no-ops)
- [ ] Projeto inteiro OK

---

## T12: Retry com Budget (TDD)

### Pilar 1: Mapeamento de Impacto

**Arquivos envolvidos:**
- `app/internal/adapters/retry/retry.go`
- `app/internal/adapters/retry/retry_test.go`
- `app/internal/adapters/retry/doc.go`

**Interfaces/ports afetados:** Nenhum (utilitario interno)

**Dados impactados:**
- Config: MaxAttempts, Budget (time.Duration)

**Riscos:**
- Budget nao respeitado causa timeout infinito
- Backoff sem jitter causa thundering herd

**Criterios de aceite:**
- [ ] Config com MaxAttempts=3, Budget=30s por default
- [ ] Do() respeita context deadline (para imediatamente)
- [ ] Do() para apos MaxAttempts tentativas
- [ ] Do() para quando budget total esgota
- [ ] Backoff linear entre tentativas
- [ ] Retorna ultimo erro quando todas tentativas falham
- [ ] Cobertura >= 90%

### Pilar 2: Sub-tarefas

1. **T12.1** - Testes (RED)
2. **T12.2** - Implementacao (GREEN) + doc.go

### Pilar 3: Checklist de Revisao

- [ ] `git diff --stat` mostra APENAS retry/
- [ ] Nao depende de nenhuma interface especifica
- [ ] Context.Done() verificado em cada iteracao
- [ ] Sem goroutines leaked

### Pilar 4: Validacao com Evidencias

```bash
cd app
go test ./internal/adapters/retry/... -v -race -cover
go test ./... -race
```

- [ ] Retry para apos max tentativas
- [ ] Retry para quando context cancelado
- [ ] Retry para quando budget esgota
- [ ] Cobertura >= 90%
- [ ] Projeto inteiro OK

---

## T13: Gateway Client + Server (TDD)

### Pilar 1: Mapeamento de Impacto

**Arquivos envolvidos:**
- `app/internal/adapters/gateway/client.go`
- `app/internal/adapters/gateway/client_test.go`
- `app/internal/adapters/gateway/server.go`

**Interfaces/ports afetados:**
- Client implementa `ports.Gateway` (Authorize)

**Dados impactados:**
- Consome AuthRequest, produz AuthResponse
- Protocolo: length-prefixed JSON sobre TCP

**Riscos:**
- PAN completo enviado ao gateway (violacao PCI DSS)
- mTLS mal configurado aceita conexoes sem certificado
- Timeout nao respeitado trava o POS
- Server concorrente com race conditions

**Criterios de aceite:**
- [ ] Client implementa ports.Gateway com compile-time check
- [ ] Client valida AuthRequest antes de enviar (req.Validate())
- [ ] Client NUNCA recebe PAN completo (so MaskedPAN)
- [ ] Client respeita context deadline
- [ ] Client suporta mTLS (tlsConfig opcional)
- [ ] Server responde 70% aprovado, 30% rejeitado (crypto/rand)
- [ ] Server suporta mTLS (RequireAndVerifyClientCert)
- [ ] Server graceful shutdown via context
- [ ] Protocolo: 2-byte big-endian length prefix + JSON
- [ ] Teste de integracao: client <-> server
- [ ] Cobertura client >= 75%

### Pilar 2: Sub-tarefas

1. **T13.1** - Server (mock gateway)
   - server.go: TCP listener, JSON protocol, random responses
   - **Fim:** Server aceita conexoes

2. **T13.2** - Client testes (RED)
   - client_test.go: Testes de integracao com server
   - **Fim:** Testes escritos, FALHAM

3. **T13.3** - Client implementacao (GREEN)
   - client.go: Implementa ports.Gateway
   - **Fim:** Testes passam

### Pilar 3: Checklist de Revisao

- [ ] `git diff --stat` mostra APENAS gateway/
- [ ] Client implementa ports.Gateway (compile-time check)
- [ ] Client chama req.Validate() antes de enviar
- [ ] AuthRequest.MaskedPAN deve conter asteriscos (validacao ja existe)
- [ ] Server usa crypto/rand (nao math/rand)
- [ ] Server thread-safe (WaitGroup, goroutines por conexao)
- [ ] Erros wrappados com contexto
- [ ] Nao importa domain/ diretamente (so ports/)

### Pilar 4: Validacao com Evidencias

```bash
cd app
go test ./internal/adapters/gateway/... -v -race -cover
go test ./... -race
```

- [ ] Client envia request e recebe response
- [ ] Client respeita timeout
- [ ] Server responde com aprovado/rejeitado
- [ ] Race detector limpo (-race)
- [ ] Cobertura >= 75%
- [ ] Projeto inteiro OK

---

## T14: Storage SQLite com sqlc (TDD)

### Pilar 1: Mapeamento de Impacto

**Arquivos envolvidos:**
- `app/internal/adapters/storage/schema/migrations.sql`
- `app/internal/adapters/storage/queries/transactions.sql`
- `app/sqlc.yaml`
- `app/internal/adapters/storage/db.go` (gerado)
- `app/internal/adapters/storage/models.go` (gerado)
- `app/internal/adapters/storage/transactions.sql.go` (gerado)
- `app/internal/adapters/storage/repository.go`
- `app/internal/adapters/storage/repository_test.go`

**Interfaces/ports afetados:**
- SQLiteRepository implementa `ports.TransactionRepository` (Save, FindByID, List)

**Dados impactados:**
- TransactionRecord persistido em SQLite
- Campo masked_pan NUNCA contem PAN completo

**Riscos:**
- SQL injection se queries nao forem parametrizadas (sqlc elimina isso)
- PAN completo salvo no banco (violacao PCI DSS critica)
- Schema migration falha em producao

**Criterios de aceite:**
- [ ] Schema DDL cria tabela transactions com todos os campos
- [ ] Campo masked_pan TEXT NOT NULL
- [ ] Queries sqlc: SaveTransaction, FindTransactionByID, ListTransactions
- [ ] sqlc generate produz codigo type-safe
- [ ] Repository implementa ports.TransactionRepository (compile-time check)
- [ ] Save chama tx.Validate() antes de inserir
- [ ] FindByID retorna domain.ErrNotFound quando nao encontra
- [ ] List retorna ordenado por timestamp DESC
- [ ] Close() libera recursos
- [ ] Teste de integracao com SQLite real (nao mock)
- [ ] PAN NUNCA salvo completo (verified no teste)
- [ ] Cobertura >= 75%

### Pilar 2: Sub-tarefas

1. **T14.1** - Schema + queries + sqlc
   - migrations.sql, transactions.sql, sqlc.yaml
   - Rodar `sqlc generate`
   - **Fim:** Codigo gerado compila

2. **T14.2** - Repository testes (RED)
   - repository_test.go: Save, FindByID, List, not found
   - **Fim:** FALHAM

3. **T14.3** - Repository implementacao (GREEN)
   - repository.go: SQLiteRepository
   - **Fim:** Testes passam

### Pilar 3: Checklist de Revisao

- [ ] `git diff --stat` mostra APENAS storage/
- [ ] Implementa ports.TransactionRepository (compile-time check)
- [ ] ZERO concatenacao SQL (tudo via sqlc)
- [ ] Save() chama Validate() no TransactionRecord
- [ ] FindByID() retorna domain.ErrNotFound
- [ ] Nenhum PAN completo em nenhum lugar

### Pilar 4: Validacao com Evidencias

```bash
cd app
go test ./internal/adapters/storage/... -v -race -cover
go test ./... -race

# Verificar sqlc
sqlc diff  # nenhuma diferenca
```

- [ ] Save persiste registro corretamente
- [ ] FindByID recupera registro salvo
- [ ] FindByID retorna ErrNotFound para ID inexistente
- [ ] List retorna todos os registros ordenados
- [ ] PAN no banco esta mascarado (contem asteriscos)
- [ ] Cobertura >= 75%
- [ ] Projeto inteiro OK

---

## T15: Processador de Transacao (TDD)

### Pilar 1: Mapeamento de Impacto

**Arquivos envolvidos:**
- `app/internal/domain/transaction/processor.go`
- `app/internal/domain/transaction/processor_test.go`
- `app/internal/domain/transaction/composite_validator.go`
- `app/internal/domain/transaction/entity.go`
- `app/internal/domain/transaction/doc.go`

**Interfaces/ports afetados:**
- Processor implementa `ports.TransactionProcessor` (Process)
- CompositeCardValidator implementa `ports.CardValidator` (ValidateCard)
- Depende de: CardReader, CardValidator, Gateway, TransactionWriter, PANMasker, Logger, Tracer, MetricsRecorder

**Dados impactados:**
- Consome TLV bytes + amount + currency
- Produz TransactionResult
- Persiste TransactionRecord

**Riscos:**
- PAN exposto em log, resultado ou banco
- Falha no gateway nao salva registro (perda de auditoria)
- Race condition em chamadas concorrentes
- Retry sem budget total trava indefinidamente

**Criterios de aceite:**
- [ ] Fluxo 6 passos: ReadCard -> Validate -> Mask -> Gateway -> Save -> Result
- [ ] Cartao valido + gateway aprova = Approved=true, salvo
- [ ] Cartao valido + gateway rejeita = Approved=false, salvo
- [ ] PAN invalido = erro, gateway NAO chamado, validation_error salvo
- [ ] Cartao expirado = erro, gateway NAO chamado
- [ ] CVM invalido = erro, gateway NAO chamado
- [ ] TLV malformado = erro, gateway NAO chamado
- [ ] Gateway timeout = erro, communication_error salvo
- [ ] PAN SEMPRE mascarado em Result, logs e store
- [ ] Metricas registradas para cada transacao
- [ ] Metricas de validacao registradas para cada erro
- [ ] Tracing spans criados e finalizados
- [ ] Functional options: WithTimeout, WithMaxRetries
- [ ] CompositeCardValidator compoe PAN + Expiry + CVM
- [ ] Compile-time checks para Processor e CompositeCardValidator
- [ ] Cobertura >= 85%

### Pilar 2: Sub-tarefas

1. **T15.1** - Entity + CompositeValidator
   - entity.go: Result struct
   - composite_validator.go: CompositeCardValidator
   - **Fim:** Compila

2. **T15.2** - Processor testes (RED)
   - processor_test.go: Todos os cenarios (aprovado, rejeitado, PAN invalido, expirado, CVM invalido, TLV malformado, gateway timeout, PAN mascarado, metricas, tracing)
   - Test harness com fakes
   - **Fim:** Testes escritos, FALHAM

3. **T15.3** - Processor implementacao (GREEN)
   - processor.go: 6-step flow + functional options
   - **Fim:** Todos os testes passam

4. **T15.4** - Doc
   - doc.go
   - **Fim:** Godoc completo

### Pilar 3: Checklist de Revisao

- [ ] `git diff --stat` mostra APENAS transaction/
- [ ] Implementa ports.TransactionProcessor (compile-time check)
- [ ] TODAS as dependencias sao interfaces (ports)
- [ ] PAN NUNCA aparece em Result.MaskedPAN sem mascara
- [ ] PAN NUNCA aparece em logs (verificar todas as chamadas a Logger)
- [ ] Registro SEMPRE salvo (mesmo em erro de gateway)
- [ ] Nao importa adapters/ (apenas ports/)
- [ ] Functional options com defaults sensiveis
- [ ] Erros wrappados com contexto

### Pilar 4: Validacao com Evidencias

```bash
cd app
go test ./internal/domain/transaction/... -v -race -cover
go test ./... -race
```

- [ ] Cartao valido + aprovado: Result.Approved == true, salvo no store
- [ ] Cartao valido + rejeitado: Result.Approved == false, salvo
- [ ] PAN invalido: erro retornado, gateway NAO chamado, validation_error salvo
- [ ] Cartao expirado: erro retornado, gateway NAO chamado
- [ ] CVM invalido: erro retornado, gateway NAO chamado
- [ ] TLV malformado: erro retornado, nada salvo
- [ ] Gateway timeout: erro retornado, communication_error salvo
- [ ] Result.MaskedPAN contem asteriscos (NUNCA PAN completo)
- [ ] Logger chamado com maskedPAN (NUNCA PAN completo)
- [ ] Store recebe MaskedPAN (NUNCA PAN completo)
- [ ] Metricas: RecordTransaction chamado
- [ ] Metricas: RecordValidationError chamado em erro de validacao
- [ ] Tracing: spans criados e finalizados
- [ ] Cobertura >= 85%
- [ ] Projeto inteiro OK

---

## T16: Config + Container + CLI

### Pilar 1: Mapeamento de Impacto

**Arquivos envolvidos:**
- `app/internal/config/config.go`
- `app/internal/config/config_test.go`
- `app/internal/container/container.go`
- `app/cmd/cli/main.go`
- `app/cmd/cli/dto/input.go`
- `app/cmd/cli/dto/input_test.go`
- `app/cmd/cli/dto/output.go`
- `app/cmd/cli/dto/output_test.go`
- `app/cmd/gateway/main.go`

**Interfaces/ports afetados:**
- Container monta todas as dependencias (wiring)
- DTOs usam ports.TransactionResult

**Dados impactados:**
- Config: env vars (GATEWAY_ADDR, DATABASE_PATH, GATEWAY_TIMEOUT, etc.)
- Input DTO: CardDataHex, Amount, Currency
- Output DTO: TransactionID, Approved, Reason, MaskedPAN, AuthCode

**Riscos:**
- Container com dependencia circular
- Config sem default sensivel causa crash em producao
- CLI expoe PAN completo no stdout
- DTO sem Validate() permite dados invalidos

**Criterios de aceite:**
- [ ] Config carrega de env vars com defaults sensiveis
- [ ] Config suporta: GATEWAY_ADDR, DATABASE_PATH, GATEWAY_TIMEOUT, MAX_RETRIES, LOG_LEVEL, TLS_CERT_FILE, TLS_KEY_FILE, TLS_CA_FILE
- [ ] Container.New() monta todas as dependencias de producao
- [ ] Container.Close() libera recursos (db, etc.)
- [ ] Container usa TLS quando certs configurados
- [ ] CLI cria default card, processa transacao, imprime resultado
- [ ] CLI imprime APENAS PAN mascarado
- [ ] Input DTO: Validate() verifica hex valido, amount > 0, currency 3 chars
- [ ] Output DTO: NewProcessTransactionOutput() so aceita MaskedPAN
- [ ] Gateway entry point com flags (-addr, -cert, -key, -ca)
- [ ] Graceful shutdown em ambos (SIGINT/SIGTERM)
- [ ] Cobertura config >= 90%, DTOs >= 90%

### Pilar 2: Sub-tarefas

1. **T16.1** - Config + testes
   - config.go + config_test.go
   - **Fim:** Testes passam, cobertura >= 90%

2. **T16.2** - DTOs + testes
   - input.go, input_test.go, output.go, output_test.go
   - **Fim:** Testes passam, cobertura >= 90%

3. **T16.3** - Container
   - container.go: New(), Close(), buildTLSConfig()
   - **Fim:** Compila, monta todas as deps

4. **T16.4** - CLI + Gateway entry points
   - cmd/cli/main.go, cmd/gateway/main.go
   - **Fim:** `go run app/cmd/cli/main.go` executa

### Pilar 3: Checklist de Revisao

- [ ] `git diff --stat` mostra APENAS config/, container/, cmd/
- [ ] Container injeta APENAS interfaces (nunca tipos concretos no campo)
- [ ] Container.Close() nao vaza recursos
- [ ] CLI stdout NUNCA mostra PAN completo
- [ ] DTO output NUNCA contem PAN completo
- [ ] Config defaults sao sensiveis (nao vazios)
- [ ] Graceful shutdown implementado
- [ ] `gofmt -l app/` limpo
- [ ] `cd app && go vet ./...` limpo

### Pilar 4: Validacao com Evidencias

```bash
cd app

# Testes unitarios
go test ./internal/config/... -v -race -cover
go test ./cmd/cli/dto/... -v -race -cover

# Build
go build ./cmd/cli/...
go build ./cmd/gateway/...

# Projeto inteiro
go test ./... -v -race -cover
```

- [ ] Config carrega defaults corretamente
- [ ] Config respeita env vars quando definidas
- [ ] Input DTO rejeita hex invalido
- [ ] Input DTO rejeita amount <= 0
- [ ] Input DTO rejeita currency != 3 chars
- [ ] Output DTO contem apenas MaskedPAN
- [ ] CLI compila e executa
- [ ] Gateway compila e executa
- [ ] Cobertura config >= 90%
- [ ] Cobertura DTOs >= 90%
- [ ] Projeto inteiro OK

---

## T17: Docker + CI/CD + README

### Pilar 1: Mapeamento de Impacto

**Arquivos envolvidos:**
- `docker/Dockerfile`
- `docker/docker-compose.yml`
- `docker/prometheus/prometheus.yml`
- `docker/grafana/dashboards/emv-transactions.json`
- `.github/workflows/ci.yml`
- `README.md`

**Interfaces/ports afetados:** Nenhum (infra)

**Dados impactados:** Nenhum

**Riscos:**
- Dockerfile nao compila com app/ path
- CI nao encontra go.mod dentro de app/
- Docker compose monta volumes incorretos
- README desatualizado com estrutura antiga

**Criterios de aceite:**
- [ ] Dockerfile multi-stage: dev, builder, cli (scratch), gateway (scratch)
- [ ] Dockerfile compila a partir de app/ (WORKDIR correto)
- [ ] docker-compose sobe: gateway, cli, jaeger, prometheus, grafana
- [ ] Non-root user nos containers scratch (65534:65534)
- [ ] CI pipeline: fmt-check, vet, lint, test, coverage, gosec, govulncheck, build
- [ ] CI roda `cd app && ...` para comandos Go
- [ ] Cobertura minima 80% no CI
- [ ] README documenta: arquitetura, como rodar, como testar, decisoes tecnicas
- [ ] README reflete estrutura com app/

### Pilar 2: Sub-tarefas

1. **T17.1** - Dockerfile + docker-compose
   - Atualizar paths para app/
   - **Fim:** `docker-compose build` funciona

2. **T17.2** - CI pipeline
   - Atualizar ci.yml para app/
   - **Fim:** Pipeline definido

3. **T17.3** - README
   - Documentar arquitetura, stack, como rodar, como testar
   - **Fim:** README completo

### Pilar 3: Checklist de Revisao

- [ ] `git diff --stat` mostra APENAS docker/, .github/, README.md
- [ ] Dockerfile WORKDIR aponta para app/
- [ ] CI roda dentro de app/
- [ ] Nenhum codigo Go alterado nesta feature
- [ ] README reflete estrutura atual

### Pilar 4: Validacao com Evidencias

```bash
# Docker
docker build -f docker/Dockerfile --target cli app/
docker build -f docker/Dockerfile --target gateway app/

# Projeto inteiro
cd app && go test ./... -v -race -cover

# Verificacao final
cd app && go vet ./...
cd app && gofmt -l .
cd app && go build ./cmd/...
```

- [ ] Docker build CLI OK
- [ ] Docker build Gateway OK
- [ ] Todos os testes passam
- [ ] Vet limpo
- [ ] Fmt limpo
- [ ] Build OK
- [ ] README revisado

---

# PARTE 4 - GRAFO DE DEPENDENCIAS

```
T01 (setup)
    ├── T02 (ports + erros)
    │       ├── T10 (fakes)
    │       ├── T11 (observability)
    │       ├── T13 (gateway client + server)
    │       └── T14 (storage sqlc)
    ├── T03 (TLV parser)
    │       └── T08 (card + card reader)
    ├── T04 (Luhn)
    │       └── T05 (PAN validator + BCD)
    ├── T06 (expiry validator)
    ├── T07 (CVM validator)
    └── T09 (PAN masker) [depende de T02 para interface]

T12 (retry) [independente, so precisa T01]

T03 + T05 + T06 + T07 + T08 + T09 + T10 + T11 + T12 + T13 + T14
    └── T15 (processor) - depende de TODOS acima

T15 └── T16 (config + container + CLI)

T16 └── T17 (docker + CI + README)
```

**Ordem de execucao recomendada:**

```
Fase 1: T01 (setup)
Fase 2: T02 (ports + erros) — base para tudo
Fase 3: T03, T04, T06, T07, T09, T10, T11, T12 (paralelos)
Fase 4: T05 (depende T04), T08 (depende T03), T13, T14 (dependem T02)
Fase 5: T15 (processor — depende de todos)
Fase 6: T16 (config + container + CLI)
Fase 7: T17 (docker + CI + README)
```

---

# PARTE 5 - VALIDACAO END-TO-END

Apos TODAS as features implementadas, executar:

```bash
cd app

# 1. Testes completos
go test ./... -v -race -cover

# 2. Cobertura >= 80%
go test ./... -coverprofile=coverage.out
go tool cover -func=coverage.out | grep total

# 3. Qualidade
go vet ./...
gofmt -l .
golangci-lint run

# 4. Seguranca
gosec ./...
govulncheck ./...

# 5. Build
go build -trimpath -o ../bin/emv-processor ./cmd/cli/...
go build -trimpath -o ../bin/gateway ./cmd/gateway/...

# 6. Docker
docker-compose -f ../docker/docker-compose.yml build

# 7. Execucao
go run ./cmd/cli/...
```

**Checklist final:**
- [ ] `go test ./... -race` — PASS
- [ ] Cobertura total >= 80%
- [ ] `go vet ./...` — limpo
- [ ] `gofmt -l .` — limpo
- [ ] `golangci-lint run` — limpo
- [ ] `gosec ./...` — sem vulnerabilidades
- [ ] `govulncheck ./...` — sem CVEs
- [ ] Build CLI e Gateway — OK
- [ ] Docker build — OK
- [ ] Executar CLI — transacao processada
- [ ] Testar cartao expirado — rejeitado
- [ ] Testar PAN invalido — rejeitado com erro Luhn
- [ ] Testar CVM invalido — rejeitado
- [ ] Verificar SQLite — PAN mascarado em todos registros
- [ ] stdout CLI — PAN mascarado
- [ ] Todas as structs com metodos tem interface em ports/
- [ ] Compile-time checks presentes em TODAS as implementacoes
- [ ] Nenhum import de adapters/ em domain/
- [ ] Nenhum import de domain/ em adapters/ (apenas ports/)
