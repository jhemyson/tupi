# EMV Processor

Projeto desenvolvido em Go para o desafio técnico de processamento EMV. O requisito original pedia um fluxo básico de TLVs, validação de cartão, gateway mock, testes e persistência. A estratégia adotada aqui foi atender ao desafio e, ao mesmo tempo, elevar a entrega para algo mais próximo de um sistema real de pagamentos: arquitetura em camadas, wire protocol ISO 8583, SQLite com migrations e `sqlc`, observabilidade real com OpenTelemetry, stack Docker integrada e ambiente de desenvolvimento com devcontainer.

## Visão Geral

O sistema processa uma transação EMV de ponta a ponta:

1. lê os TLVs do cartão (`5A`, `5F24`, `9F34`);
2. valida PAN, data de validade e CVM;
3. monta uma requisição de autorização;
4. envia a transação para um gateway mock via ISO 8583 sobre TCP/TLS;
5. persiste o resultado em SQLite;
6. expõe traces, métricas e logs correlacionados.

## O Que Foi Entregue Além do Mínimo do Teste
- observabilidade real com OpenTelemetry, OTLP, Jaeger, Prometheus e Grafana;
- propagação distribuída de contexto entre `cli` e `gateway`, inclusive no wire protocol;
- `devcontainer` para reduzir diferença entre ambiente local e ambiente integrado;
- pipeline de qualidade com `gofmt`, `go vet`, testes, migration check, `sqlc generate`, lint e segurança.

## Aderência ao Desafio

| Requisito do teste | Como foi atendido | Diferencial agregado |
| --- | --- | --- |
| Linguagem em Go/Kotlin/Java/Rust | Implementado em Go 1.25 | Estrutura pronta para CI, Docker e devcontainer |
| Processamento básico EMV com TLVs | Leitura e parsing dos TLVs `5A`, `5F24` e `9F34` | Helpers reutilizáveis em `pkg/emv` e validação isolada por responsabilidade |
| Fluxo da transação | Leitura do cartão, validação, autorização, persistência e retorno | Use case explícito, retry, timeout, logs e métricas |
| Gateway mock | Gateway TCP/TLS simulando autorização aprovada ou rejeitada | Wire protocol ISO 8583 e modos determinísticos para testes e observabilidade |
| Testes automatizados | Testes unitários e de integração de adapters | Cenários observáveis automatizados com Docker |
| Registro da transação em JSON ou SQLite | Persistência em SQLite | Migrations versionadas e repositório com `sqlc` |
| Organização e documentação | README, estrutura modular e separação de camadas | Observabilidade, stack integrada e documentação operacional |

## Arquitetura

```mermaid
flowchart LR
    CLI["CLI / cmd/cli"] --> UC["Use Case / ProcessTransaction"]
    UC --> CR["Card Reader"]
    UC --> VAL["Validators"]
    UC --> GW["Gateway Client"]
    UC --> DB["SQLite Repository"]
    GW --> ISO["ISO 8583 Codec"]
    GW --> SRV["Gateway Mock"]
    CLI --> OTEL["OpenTelemetry"]
    SRV --> OTEL
    OTEL --> COL["OTel Collector"]
    COL --> JAEGER["Jaeger"]
    COL --> PROM["Prometheus"]
    PROM --> GRAFANA["Grafana"]
```

### Princípios aplicados

- domínio isolado de detalhes de transporte e persistência;
- validações de negócio concentradas em entidades, validators e use case;
- adapters explícitos para cartão, gateway, banco e observabilidade;
- composition root único para montagem das dependências;
- contratos pequenos e testáveis.

## Estrutura do Projeto

```text
app/
├── cmd/
│   ├── cli/                          # Entrada do terminal de pagamento
│   └── gateway/                      # Gateway mock TCP/TLS
├── config/                           # Configuração por ambiente
├── internal/
│   ├── container/                    # Composition root
│   ├── payment/
│   │   ├── emv/                      # Helpers neutros de dados EMV
│   │   ├── entity/                   # Entidades e invariantes de domínio
│   │   ├── infra/
│   │   │   ├── cardreader/           # Leitura de TLVs
│   │   │   ├── database/             # Repositório SQLite + código gerado por sqlc
│   │   │   ├── gateway/              # Client/server do gateway mock
│   │   │   └── validator/            # Validadores de PAN, validade e CVM
│   │   └── usecase/                  # Orquestração do fluxo de transação
│   └── shared/
│       ├── database/                 # Abertura do banco e migrations
│       ├── errors/                   # Erros compartilhados
│       └── observability/            # Logger, tracing, métricas e runtime OTel
├── pkg/
│   ├── emv/tlv/                      # Parser TLV
│   ├── encoding/bcd/                 # Encoding/decoding BCD
│   ├── iso8583/                      # Codec ISO 8583
│   ├── luhn/                         # Algoritmo de Luhn
│   ├── masker/                       # Mascaramento de PAN
│   └── retry/                        # Política de retry reutilizável
└── sqlc.yaml                         # Geração de queries tipadas

docker/
├── docker-compose.yml                # Stack integrada com observabilidade
├── grafana/                          # Dashboard e provisioning
├── otelcol/                          # Configuração do OTel Collector
└── prometheus/                       # Configuração do Prometheus

.devcontainer/                        # Ambiente de desenvolvimento em container
scripts/                              # Scripts operacionais e de validação
docs/img/                             # Evidências visuais do Jaeger e Grafana
requisitos-teste.md                   # Desafio original
```

## Fluxo da Transação

1. A `cli` recebe TLV em hexadecimal, valor e moeda.
2. O `CardReader` extrai `PAN`, data de validade e `CVM`.
3. O `CompositeCardValidator` aplica Luhn, data e método de verificação do portador.
4. O caso de uso mascara o PAN imediatamente e cria o identificador da transação.
5. O gateway client extrai o PAN real do `EMVData` apenas no adapter, monta a mensagem ISO 8583 e envia ao gateway mock.
6. O gateway responde com autorização aprovada ou rejeitada.
7. O resultado é persistido em SQLite.
8. Traces, métricas e logs são emitidos ao longo do fluxo.

## Decisões Técnicas Relevantes

### Dinheiro em centavos

O valor da transação é tratado como `int64` em centavos em todo o domínio. Isso evita inconsistência de arredondamento e é mais adequado para processamento financeiro.

### SQLite com migrations e `sqlc`

- o schema é versionado em `internal/shared/database/migrations`;
- as migrations são aplicadas no bootstrap da aplicação e validadas no CI;
- as queries de negócio do repositório são geradas com `sqlc`, reduzindo SQL manual no runtime.

### ISO 8583 no gateway

O gateway mock usa ISO 8583 binário para os campos críticos do fluxo de autorização. O framing por `length-prefix` de 2 bytes permanece no adapter de transporte, separado do codec.

### Segurança do PAN

- o PAN é mascarado assim que entra no fluxo de negócio;
- o PAN real só existe temporariamente no adapter do gateway para montar o field 2 do ISO 8583;
- o PAN real não é logado, não é persistido e não aparece no resultado exibido pela `cli`.

## Como Executar

### Pré-requisitos

- Go 1.25
- Docker e Docker Compose

### 1. Rodar testes localmente

```bash
cd app
go test ./...
go vet ./...
```

### 2. Executar localmente sem Docker

Em um terminal:

```bash
cd app
go run ./cmd/gateway/...
```

Em outro terminal:

```bash
cd app
CLI_CARD_SCENARIO=default CLI_AMOUNT=123.45 CLI_CURRENCY=BRL go run ./cmd/cli/...
```

Se quiser informar o TLV manualmente, use `CLI_CARD_DATA_HEX` no lugar de `CLI_CARD_SCENARIO`.

### 3. Executar a stack integrada com observabilidade

Gerar certificados mTLS:

```bash
./scripts/gen-certs.sh
```

Subir a stack:

```bash
docker compose -f docker/docker-compose.yml up -d --build gateway otel-collector jaeger prometheus grafana
```

Executar uma transação manual:

```bash
docker compose --profile manual -f docker/docker-compose.yml run --rm --build cli
```

Endpoints da stack:

- Grafana: `http://localhost:3000`
- Prometheus: `http://localhost:9090`
- Jaeger: `http://localhost:16686`

Credenciais padrão do Grafana:

- usuário: `admin`
- senha: `admin`

### 4. Validar cenários de sucesso e erro

O script abaixo sobe a stack, executa cenários equivalentes a sucesso, rejeição de negócio, erro de validação e erro de comunicação, e depois consulta o Prometheus:

```bash
./scripts/validate-observability-scenarios.sh
```

Ele cobre:

- `approved`: equivalente a fluxo bem-sucedido;
- `declined`: resposta negativa do gateway;
- `expired_card` e `invalid_luhn`: equivalentes a erro do chamador;
- `gateway_forced_close`: equivalente a falha de dependência/comunicação.

### 5. Usar o devcontainer

O devcontainer foi preparado para aproximar o ambiente de desenvolvimento do ambiente integrado do projeto:

- usa a mesma base de build do Dockerfile da aplicação;
- instala ferramentas de desenvolvimento e qualidade (`golangci-lint`, `gosec`, `govulncheck`);
- monta o workspace em `/workspace`;
- sobe serviços de apoio dedicados em portas alternativas para evitar conflito com a stack principal.

Portas do devcontainer:

- Grafana: `http://localhost:3001`
- Prometheus: `http://localhost:9091`
- Jaeger: `http://localhost:16687`

Observação: para o fluxo completo com `gateway`, `collector`, Prometheus e Grafana integrados, a stack canônica continua sendo `docker/docker-compose.yml`.

## Observabilidade

### Stack

```text
emv-cli / emv-gateway
        -> OTLP HTTP
        -> OTel Collector
        -> Jaeger
        -> Prometheus
        -> Grafana
```

### O que está instrumentado

- spans do fluxo principal (`payment.ProcessTransaction`, `payment.ReadCard`, `payment.ValidateCard`);
- spans e métricas do gateway client e do gateway server;
- spans e métricas do repositório SQLite;
- logs correlacionados com `trace_id` e `span_id`;
- propagação distribuída de contexto entre `cli` e `gateway` usando `traceparent` no field 63 do ISO 8583.

### Trace distribuído no Jaeger

![Trace distribuído entre emv-cli e emv-gateway no Jaeger](docs/img/jaeger.png)

### Dashboard no Grafana

![Dashboard do EMV Processor no Grafana](docs/img/grafana.png)

O dashboard provisionado acompanha, entre outros pontos:

- throughput de transações;
- taxa de aprovação e rejeição;
- latência da transação;
- falhas de validação;
- tentativas de retry;
- response codes do gateway;
- operações de persistência.

## Qualidade, Testes e Validação

### Testes e checks locais

```bash
cd app
go test ./...
go vet ./...
sqlc generate
```

### O que a pipeline cobre

- formatação com `gofmt`;
- `go vet`;
- validação das migrations;
- `sqlc generate` com verificação de diff;
- testes com cobertura e `-race`;
- lint;
- análise estática de segurança;
- checagem de vulnerabilidades;
- build da `cli` e do `gateway`.

## Segurança e Resiliência

- TLS/mTLS no canal entre `cli` e `gateway`;
- retry configurável com timeout por tentativa;
- persistência obrigatória do resultado da transação;
- mascaramento de PAN em logs, banco e saída final;
- separação explícita entre dado sensível e dado de transporte;
- gateway mock com modos controlados para simular cenários de erro.

## Simplificações Conscientes

Para manter o escopo compatível com um teste técnico, algumas decisões foram conscientemente limitadas:

- o codec ISO 8583 implementa o subconjunto de fields necessário ao fluxo da autorização mock;
- o gateway representa um adquirente simulado, não uma integração real com rede externa;
- a persistência usa SQLite por simplicidade operacional e facilidade de teste;
- o foco foi confiabilidade do fluxo, clareza arquitetural e evidência de engenharia, não volume de features.

## Conclusão

O desafio pedia um processador EMV básico. A entrega foi conduzida para mostrar domínio técnico além do mínimo: modelagem de domínio, escolhas seguras para valores monetários, wire protocol mais realista, persistência versionada, observabilidade distribuída, automação de cenários e ambiente de desenvolvimento containerizado.

Em outras palavras: o projeto não apenas cumpre o teste, mas demonstra capacidade de estruturar um sistema pequeno com preocupações reais de engenharia, operação e evolução.
