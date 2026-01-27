# Go Microservices für Retail

Microservices-System mit Go für ein Retail-Szenario. Demonstriert Clean Architecture, Event-Driven Design und Production-Best-Practices.

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

## Services

- **catalog-service**: Produktkatalog und Verfügbarkeit, publiziert Events via Outbox Pattern
- **pricing-service**: Preisberechnung basierend auf Kundentier, konsumiert Events via Inbox Pattern

## Was kann man damit machen?

**Beispiel-Workflow**:
1. Produkt erstellen → `POST /v1/products` (catalog-service)
2. Verfügbarkeit aktualisieren → `PATCH /v1/products/{id}/availability`
3. Event wird automatisch an pricing-service gesendet (via NATS)
4. Preis abfragen → `GET /v1/prices?productId=xxx&customerTier=gold`

**Features**:
- Produktkatalog-Verwaltung mit Verfügbarkeit
- Dynamische Preisberechnung basierend auf Kundentier (Standard/Silver/Gold/Platinum)
- Event-Driven Synchronisation zwischen Services
- Production-ready Observability (Logs, Metrics, Traces)
- Reliable Event Delivery (Outbox/Inbox Patterns)

## Quick Start

```bash
make start    # Startet alles (Infrastructure + Services)
make logs     # Logs anschauen
make status   # Status prüfen
make stop     # Alles stoppen
```

### Setup

```bash
cp .env.example .env
make up       # Infrastructure starten
make migrate  # Migrationen ausführen
make test     # Tests ausführen
```

## Architektur

**Clean/Hexagonal Architecture**: `domain/` → `app/` → `adapters/`

**Event-Driven Patterns**:
- **Outbox Pattern** (catalog-service): Transaktionales Event-Publishing mit Background Poller
- **Inbox Pattern** (pricing-service): Idempotente Event-Verarbeitung via Deduplizierung

**Observability**: Structured Logging (Zerolog), Prometheus Metrics, Jaeger Tracing, Grafana Dashboards

**Security**: Input Validation, Security Headers, JWT Auth (vorbereitet), Secrets via Env Vars

## Technologie-Stack

- **Go 1.22+**, **PostgreSQL 16**, **NATS JetStream**
- **Prometheus + Grafana + Jaeger** für Observability
- **Docker Compose** für lokale Entwicklung
- **Kubernetes** für Production Deployment

Siehe [ADRs](docs/decisions/) für Architektur-Entscheidungen.

## Projekt-Struktur

```
cmd/              # Service Entrypoints
internal/         # Domain Logic (domain/, app/, adapters/)
deploy/           # Docker Compose, K8s, Grafana, Prometheus
migrations/        # Database Migrations
docs/             # Architecture Docs & ADRs
scripts/          # Dev/Ops Scripts
```

## Development

**Voraussetzungen**: Go 1.22+, Docker Compose, Make

**Makefile Targets**:
```bash
make start/stop/logs/status  # Quick Start
make up/down                  # Infrastructure
make migrate                  # Database Migrations
make test/test-race/lint     # Testing & Linting
make build                   # Build Binaries
```

## API Endpoints

**catalog-service** (Port 8080):
- `GET /v1/products/{id}` - Produkt abrufen
- `POST /v1/products` - Produkt erstellen
- `PATCH /v1/products/{id}/availability` - Verfügbarkeit aktualisieren
- `GET /healthz`, `GET /readyz` - Health Checks

**pricing-service** (Port 8081):
- `GET /v1/prices?productId=xxx&customerTier=gold` - Preis berechnen
- `GET /healthz`, `GET /readyz` - Health Checks

**Beispiel**:
```bash
# Produkt erstellen
curl -X POST http://localhost:8080/v1/products \
  -H "Content-Type: application/json" \
  -d '{"sku":"PROD-001","name":"Laptop","description":"Gaming Laptop","category":"Electronics"}'

# Verfügbarkeit setzen
curl -X PATCH http://localhost:8080/v1/products/{id}/availability \
  -H "Content-Type: application/json" \
  -d '{"quantity":10,"warehouse_code":"WH-01"}'

# Preis abfragen
curl "http://localhost:8081/v1/prices?productId={id}&customerTier=gold"
```

## Monitoring

- Prometheus: http://localhost:9090
- Grafana: http://localhost:3000 (admin/admin)
- Jaeger: http://localhost:16686

## CI/CD

GitHub Actions Pipeline: Tests, Linting, Build Check, Coverage Reporting  
Branch Protection: PRs können nur gemerged werden, wenn alle Checks erfolgreich sind.

## Dokumentation

- [Architektur-Übersicht](docs/architecture.md)
- [ADRs](docs/decisions/)

## License

MIT
