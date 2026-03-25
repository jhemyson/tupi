.PHONY: build test test-cover test-fuzz lint vet fmt fmt-check sec vuln cover certs \
       docker-up docker-down sqlc-generate sqlc-check ci run-cli run-gateway clean

GO_DIR := app
BIN_DIR := bin
COVERAGE_THRESHOLD := 80

# Build
build:
	cd $(GO_DIR) && go build -trimpath -o ../$(BIN_DIR)/emv-processor ./cmd/cli/...
	cd $(GO_DIR) && go build -trimpath -o ../$(BIN_DIR)/gateway ./cmd/gateway/...

# Test
test:
	cd $(GO_DIR) && go test ./... -v -race -cover

test-cover:
	cd $(GO_DIR) && go test ./... -race -coverprofile=coverage.out
	cd $(GO_DIR) && go tool cover -func=coverage.out

test-fuzz:
	cd $(GO_DIR) && go test ./internal/domain/emv/... -fuzz FuzzTLVParse -fuzztime 5m

# Quality
lint:
	cd $(GO_DIR) && golangci-lint run

vet:
	cd $(GO_DIR) && go vet ./...

fmt:
	cd $(GO_DIR) && gofmt -w .

fmt-check:
	@test -z "$$(cd $(GO_DIR) && gofmt -l .)" || (echo "Files not formatted:" && cd $(GO_DIR) && gofmt -l . && exit 1)

# Security
sec:
	cd $(GO_DIR) && gosec ./...

vuln:
	cd $(GO_DIR) && govulncheck ./...

# Coverage gate
cover:
	@cd $(GO_DIR) && go test ./... -coverprofile=coverage.out > /dev/null 2>&1
	@TOTAL=$$(cd $(GO_DIR) && go tool cover -func=coverage.out | grep total | awk '{print $$3}' | tr -d '%'); \
	echo "Coverage: $$TOTAL%"; \
	if [ $$(echo "$$TOTAL < $(COVERAGE_THRESHOLD)" | bc) -eq 1 ]; then \
		echo "FAIL: Coverage $$TOTAL% < $(COVERAGE_THRESHOLD)%"; exit 1; \
	else \
		echo "PASS: Coverage $$TOTAL% >= $(COVERAGE_THRESHOLD)%"; \
	fi

# Certificates
certs:
	./scripts/gen-certs.sh

# Docker
docker-up:
	docker-compose -f docker/docker-compose.yml up -d --build

docker-down:
	docker-compose -f docker/docker-compose.yml down

# sqlc
sqlc-generate:
	cd $(GO_DIR) && sqlc generate

sqlc-check:
	cd $(GO_DIR) && sqlc diff

# CI quality gate
ci: fmt-check vet test build

# Run
run-cli:
	cd $(GO_DIR) && go run ./cmd/cli/...

run-gateway:
	cd $(GO_DIR) && go run ./cmd/gateway/...

# Cleanup
clean:
	rm -rf $(BIN_DIR) $(GO_DIR)/coverage.out
