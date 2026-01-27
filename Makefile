.PHONY: help start stop logs status up down migrate migrate-down migrate-create seed test test-race test-int lint fmt build clean run-catalog run-pricing

# Default target
.DEFAULT_GOAL := help

# Variables
COMPOSE_FILE := deploy/compose/docker-compose.yml
CATALOG_MIGRATIONS := migrations/catalog
PRICING_MIGRATIONS := migrations/pricing
DB_CATALOG_DSN := "postgres://postgres:postgres@localhost:5432/catalog_db?sslmode=disable"
DB_PRICING_DSN := "postgres://postgres:postgres@localhost:5433/pricing_db?sslmode=disable"

## help: Zeigt diese Hilfe an
help:
	@echo 'Usage:'
	@echo '  make <target>'
	@echo ''
	@echo 'Targets:'
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' | sed -e 's/^/ /'

## start: Startet ALLES (Infrastructure + Services) - EMPFOHLEN!
start:
	@./scripts/dev-start.sh

## stop: Stoppt ALLES (Services + Infrastructure)
stop:
	@./scripts/dev-stop.sh

## logs: Zeigt Logs aller Services
logs:
	@./scripts/dev-logs.sh

## status: Zeigt Status aller Services
status:
	@echo "=== Docker Containers ==="
	@docker ps --filter "name=catalog-db" --filter "name=pricing-db" --filter "name=nats" --format "table {{.Names}}\t{{.Status}}" 2>/dev/null || echo "Keine Container laufen"
	@echo ""
	@echo "=== Go Services ==="
	@if [ -f logs/catalog-service.pid ]; then \
		CATALOG_PID=$$(cat logs/catalog-service.pid); \
		if kill -0 $$CATALOG_PID 2>/dev/null; then \
			echo "catalog-service: ✓ Running (PID: $$CATALOG_PID)"; \
		else \
			echo "catalog-service: ✗ Not running"; \
		fi \
	else \
		echo "catalog-service: ✗ Not running"; \
	fi
	@if [ -f logs/pricing-service.pid ]; then \
		PRICING_PID=$$(cat logs/pricing-service.pid); \
		if kill -0 $$PRICING_PID 2>/dev/null; then \
			echo "pricing-service: ✓ Running (PID: $$PRICING_PID)"; \
		else \
			echo "pricing-service: ✗ Not running"; \
		fi \
	else \
		echo "pricing-service: ✗ Not running"; \
	fi

## up: Startet nur Infrastructure (Docker Compose)
up:
	docker-compose -f $(COMPOSE_FILE) up -d
	@echo "Warte auf Datenbank-Start..."
	@sleep 5

## down: Stoppt nur Infrastructure
down:
	docker-compose -f $(COMPOSE_FILE) down

## migrate: Führt alle Datenbank-Migrationen aus
migrate: migrate-catalog migrate-pricing

migrate-catalog:
	@echo "Running catalog migrations..."
	@migrate -path $(CATALOG_MIGRATIONS) -database $(DB_CATALOG_DSN) up || true

migrate-pricing:
	@echo "Running pricing migrations..."
	@migrate -path $(PRICING_MIGRATIONS) -database $(DB_PRICING_DSN) up || true

## migrate-down: Rollt die letzte Migration zurück
migrate-down: migrate-down-catalog migrate-down-pricing

migrate-down-catalog:
	migrate -path $(CATALOG_MIGRATIONS) -database $(DB_CATALOG_DSN) down 1

migrate-down-pricing:
	migrate -path $(PRICING_MIGRATIONS) -database $(DB_PRICING_DSN) down 1

## migrate-create: Erstellt eine neue Migration (usage: make migrate-create name=create_products service=catalog)
migrate-create:
	@if [ -z "$(name)" ]; then echo "Error: name parameter required"; exit 1; fi
	@if [ -z "$(service)" ]; then echo "Error: service parameter required (catalog or pricing)"; exit 1; fi
	migrate create -ext sql -dir migrations/$(service) -seq $(name)

## seed: Füllt die Datenbank mit Testdaten
seed:
	@echo "Seeding database..."
	go run scripts/seed/main.go

## test: Führt alle Unit Tests aus
test:
	go test -v -count=1 ./...

## test-race: Führt Tests mit Race Detector aus
test-race:
	go test -v -race -count=1 ./...

## test-int: Führt Integration Tests aus
test-int:
	go test -v -tags=integration -count=1 ./...

## test-coverage: Erstellt Coverage Report
test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

## lint: Führt golangci-lint aus
lint:
	golangci-lint run ./...

## fmt: Formatiert den Code
fmt:
	go fmt ./...
	goimports -w .

## build: Baut alle Binaries
build: build-catalog build-pricing

build-catalog:
	@echo "Building catalog-service..."
	go build -o bin/catalog-service ./cmd/catalog-service

build-pricing:
	@echo "Building pricing-service..."
	go build -o bin/pricing-service ./cmd/pricing-service

## clean: Entfernt Build-Artifacts
clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

## run-catalog: Startet catalog-service
run-catalog:
	go run ./cmd/catalog-service/main.go

## run-pricing: Startet pricing-service
run-pricing:
	go run ./cmd/pricing-service/main.go

## docker-build: Baut Docker Images
docker-build:
	docker build -t catalog-service:latest -f deploy/docker/Dockerfile.catalog .
	docker build -t pricing-service:latest -f deploy/docker/Dockerfile.pricing .

## deps: Installiert Go Dependencies
deps:
	go mod download
	go mod tidy

## tools: Installiert benötigte Tools
tools:
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install golang.org/x/tools/cmd/goimports@latest
	go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest
