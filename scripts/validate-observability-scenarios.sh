#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
COMPOSE_FILE="$ROOT_DIR/docker/docker-compose.yml"
CERT_DIR="$ROOT_DIR/certs"

PROM_URL=""
LAST_OUTPUT=""
LAST_STATUS=0

info() { printf '\n[INFO] %s\n' "$*"; }
ok() { printf '[ OK ] %s\n' "$*"; }
warn() { printf '[WARN] %s\n' "$*"; }
fail() { printf '[FAIL] %s\n' "$*" >&2; exit 1; }

compose() {
  docker compose -f "$COMPOSE_FILE" "$@"
}

ensure_certs() {
  if [[ -f "$CERT_DIR/ca-cert.pem" && -f "$CERT_DIR/server-cert.pem" && -f "$CERT_DIR/client-cert.pem" ]]; then
    return
  fi
  info "Certificados nao encontrados. Gerando em $CERT_DIR..."
  "$ROOT_DIR/scripts/gen-certs.sh"
}

resolve_prometheus_url() {
  local candidates=()
  local attempts=20
  if [[ -n "${PROMETHEUS_URL:-}" ]]; then
    candidates+=("$PROMETHEUS_URL")
  fi
  candidates+=("http://localhost:9090" "http://host.docker.internal:9090")

  for _ in $(seq 1 "$attempts"); do
    for url in "${candidates[@]}"; do
      if curl -sfG "$url/api/v1/query" --data-urlencode 'query=up' >/dev/null 2>&1; then
        PROM_URL="$url"
        ok "Prometheus acessivel em $PROM_URL"
        return
      fi
    done
    sleep 2
  done

  for url in "${candidates[@]}"; do
    if curl -sf "$url/-/ready" >/dev/null 2>&1; then
      PROM_URL="$url"
      ok "Prometheus acessivel em $PROM_URL"
      return
    fi
  done

  fail "Nao foi possivel acessar o Prometheus. Defina PROMETHEUS_URL se estiver dentro do devcontainer."
}

wait_for_prometheus() {
  local attempts=30
  for _ in $(seq 1 "$attempts"); do
    if curl -sfG "$PROM_URL/api/v1/query" --data-urlencode 'query=up' >/dev/null 2>&1; then
      return
    fi
    sleep 2
  done
  fail "Prometheus nao ficou pronto a tempo em $PROM_URL"
}

restart_gateway() {
  local response_code="${1:-}"
  local close_conn="${2:-false}"
  local mode="random"

  if [[ -n "$response_code" ]]; then
    mode="$response_code"
  fi
  if [[ "$close_conn" == "true" ]]; then
    mode="forced-close"
  fi

  info "Recriando gateway (modo: $mode)..."
  compose stop gateway >/dev/null 2>&1 || true
  compose rm -sf gateway >/dev/null 2>&1 || true
  GATEWAY_FORCE_RESPONSE_CODE="$response_code" \
  GATEWAY_FORCE_CLOSE_CONNECTION="$close_conn" \
    compose up -d --no-deps gateway >/dev/null
  sleep 2
}

run_cli() {
  local label="$1"
  shift

  info "Executando cenario: $label"
  set +e
  LAST_OUTPUT="$(compose --profile manual run --rm --no-deps --build "$@" cli 2>&1)"
  LAST_STATUS=$?
  set -e

  printf '%s\n' "$LAST_OUTPUT"
}

expect_success_contains() {
  local needle="$1"
  if [[ "$LAST_STATUS" -ne 0 ]]; then
    fail "Esperava sucesso, mas o comando falhou com status $LAST_STATUS"
  fi
  if [[ "$LAST_OUTPUT" != *"$needle"* ]]; then
    fail "Saida nao contem \"$needle\""
  fi
}

expect_failure_contains() {
  local needle="$1"
  if [[ "$LAST_STATUS" -eq 0 ]]; then
    fail "Esperava falha, mas o comando terminou com sucesso"
  fi
  if [[ "$LAST_OUTPUT" != *"$needle"* ]]; then
    fail "Saida de erro nao contem \"$needle\""
  fi
}

wait_for_scrape() {
  sleep 6
}

prom_query() {
  local query="$1"
  curl -sfG "$PROM_URL/api/v1/query" --data-urlencode "query=$query"
}

print_query() {
  local title="$1"
  local query="$2"
  local raw

  printf '\n### %s\n' "$title"
  raw="$(prom_query "$query")"

  if command -v jq >/dev/null 2>&1; then
    if [[ "$(echo "$raw" | jq -r '.data.result | length')" == "0" ]]; then
      printf 'sem series\n'
      return
    fi
    echo "$raw" | jq -r '
      .data.result[]
      | if (.metric | length) == 0 then
          "value=" + .value[1]
        else
          ((.metric | to_entries | sort_by(.key) | map("\(.key)=\(.value)") | join(" ")) + " value=" + .value[1])
        end
    '
    return
  fi

  printf '%s\n' "$raw"
}

main() {
  info "Mapeamento dos cenarios"
  printf '%s\n' \
    "- approved: equivalente a 2xx (fluxo bem sucedido)" \
    "- declined: negativa de negocio do gateway (response code 05)" \
    "- expired_card / invalid_luhn: equivalente a 4xx (erro do chamador/dados)" \
    "- gateway_forced_close: equivalente a 5xx (falha de dependencia/comunicacao)"

  ensure_certs

  info "Subindo stack observavel..."
  compose build cli >/dev/null
  compose up -d --build gateway
  compose up -d --force-recreate otel-collector prometheus grafana jaeger

  resolve_prometheus_url
  wait_for_prometheus

  restart_gateway "00" "false"
  run_cli "approved (2xx-equivalent)" -e CLI_CARD_SCENARIO=default
  expect_success_contains "APPROVED"
  wait_for_scrape
  ok "Cenario approved validado"

  restart_gateway "05" "false"
  run_cli "declined (gateway 05)" -e CLI_CARD_SCENARIO=default
  expect_success_contains "DECLINED"
  wait_for_scrape
  ok "Cenario declined validado"

  restart_gateway "" "false"
  run_cli "expired_card (4xx-equivalent)" -e CLI_CARD_SCENARIO=expired
  expect_failure_contains "transaction error: card validation"
  wait_for_scrape
  ok "Cenario expired_card validado"

  run_cli "invalid_luhn (4xx-equivalent)" -e CLI_CARD_SCENARIO=invalid_luhn
  expect_failure_contains "transaction error: card validation"
  wait_for_scrape
  ok "Cenario invalid_luhn validado"

  restart_gateway "05" "true"
  run_cli "gateway_forced_close (5xx-equivalent)" -e CLI_CARD_SCENARIO=default -e MAX_RETRIES=1 -e GATEWAY_TIMEOUT=1s
  expect_failure_contains "transaction error: gateway authorization"
  wait_for_scrape
  ok "Cenario gateway_forced_close validado"

  restart_gateway "" "false"

  info "Snapshot de metricas no Prometheus"
  print_query "Transactions by result" 'sum by (result) (emv_transactions_total{service_name="emv-cli"})'
  print_query "Validation errors" 'sum by (validation_type) (emv_validation_errors_total{service_name="emv-cli"})'
  print_query "Retry attempts" 'sum by (outcome) (emv_retry_attempts_total{service_name="emv-cli"})'
  print_query "Gateway response codes" 'sum by (response_code) (emv_gateway_response_codes_total{service_name="emv-gateway"})'
  print_query "Gateway requests by outcome" 'sum by (outcome) (emv_gateway_requests_total{service_name="emv-gateway"})'
  print_query "Repository operations" 'sum by (operation, outcome) (emv_repository_operations_total{service_name="emv-cli"})'

  printf '\n[ OK ] Script concluido. Confira o dashboard em http://localhost:3000\n'
}

main "$@"
