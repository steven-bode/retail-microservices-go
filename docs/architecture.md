# Architektur-Übersicht

## Systemkontext

Dieses Repository demonstriert ein produktionsreifes Microservices-System für einen Enterprise-Retail-Kunden. Es implementiert zwei Services mit asynchroner Kommunikation, Event-Driven Architecture und vollständiger Observability.

## Services

### 1. catalog-service
**Verantwortlichkeit**: Verwaltung von Produkten und deren Verfügbarkeit

**Technologie**:
- Go HTTP Server
- PostgreSQL für Persistenz
- NATS JetStream für Event Publishing

**API Endpoints**:
- `GET /v1/products/{id}` - Abruf eines Produkts
- `POST /v1/products` - Erstellung eines neuen Produkts
- `PATCH /v1/products/{id}/availability` - Aktualisierung der Verfügbarkeit

**Verhalten**:
- Schreibt transaktional in PostgreSQL
- Published Domain Events via Outbox Pattern
- Gewährleistet exactly-once publishing durch Outbox

### 2. pricing-service
**Verantwortlichkeit**: Preisberechnung und Promo-Regeln mit eigenem Read Model

**Technologie**:
- Go HTTP Server + Async Event Consumer
- PostgreSQL für Read Model
- Redis für Caching (optional)
- NATS JetStream Consumer

**API Endpoints**:
- `GET /v1/prices?productId=...&customerTier=...` - Preisabfrage mit Kundenkontext

**Verhalten**:
- Konsumiert Events von catalog-service
- Pflegt eigenes Read Model (CQRS-ähnlich)
- Idempotente Event-Verarbeitung via Inbox Pattern
- Unterstützt Backfill-Mechanismus für verpasste Events

## Architekturstil: Clean/Hexagonal Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                        CATALOG SERVICE                       │
├─────────────────────────────────────────────────────────────┤
│  Transport Layer (HTTP)                                      │
│    └─> Handler → Validation → Use Case                      │
│                                                              │
│  Application Layer                                           │
│    └─> Use Cases (Create Product, Update Availability)      │
│                                                              │
│  Domain Layer (Pure Business Logic)                         │
│    └─> Product, Availability Entities                       │
│                                                              │
│  Adapters (Ports Implementation)                            │
│    ├─> PostgreSQL Repository                                │
│    └─> Outbox Publisher                                     │
└─────────────────────────────────────────────────────────────┘
                            │
                            │ Domain Events
                            ↓
                     NATS JetStream
                            │
                            ↓
┌─────────────────────────────────────────────────────────────┐
│                        PRICING SERVICE                       │
├─────────────────────────────────────────────────────────────┤
│  Transport Layer (HTTP + Event Consumer)                    │
│    ├─> HTTP Handler                                         │
│    └─> Event Consumer → Inbox Check → Use Case             │
│                                                              │
│  Application Layer                                           │
│    └─> Use Cases (Calculate Price, Sync Product)           │
│                                                              │
│  Domain Layer                                                │
│    └─> PriceRule, PriceQuote, ProductSnapshot              │
│                                                              │
│  Adapters                                                    │
│    ├─> PostgreSQL Read Model Repository                     │
│    └─> Redis Cache (optional)                              │
└─────────────────────────────────────────────────────────────┘
```

## Datenfluss

### Synchroner Flow: Produkt erstellen
```
Client
  │
  └─> POST /v1/products
        │
        └─> catalog-service
              │
              ├─> Validate Input
              │
              ├─> Domain Logic: Create Product
              │
              └─> DB Transaction:
                    ├─> INSERT products
                    └─> INSERT outbox_events
                          (ProductCreated Event)
```

### Asynchroner Flow: Event Processing
```
Outbox Poller (catalog-service)
  │
  ├─> SELECT unpublished events FROM outbox
  │
  ├─> Publish to NATS JetStream
  │
  └─> UPDATE outbox SET published=true

NATS JetStream
  │
  └─> pricing-service Consumer
        │
        ├─> Check Inbox (event_id deduplication)
        │
        ├─> Process Event (idempotent)
        │     └─> Update Read Model
        │
        └─> DB Transaction:
              ├─> UPSERT product_snapshots
              └─> INSERT inbox_events
```

### Synchroner Flow: Preisabfrage
```
Client
  │
  └─> GET /v1/prices?productId=X&customerTier=gold
        │
        └─> pricing-service
              │
              ├─> Load Product Snapshot from Read Model
              │
              ├─> Load applicable Price Rules
              │
              ├─> Domain Logic: Calculate Price
              │     └─> Apply Tier Discount
              │     └─> Apply Promotions
              │
              └─> Return PriceQuote
```

## Zuverlässigkeitsmuster

### Outbox Pattern (catalog-service)
- **Problem**: Atomare Persistierung + Event Publishing
- **Lösung**: Events werden in derselben DB-Transaktion wie Business-Daten geschrieben
- **Poller**: Separater Background-Worker published Events aus Outbox

### Inbox Pattern (pricing-service)
- **Problem**: Verhinderung von Duplicate Processing bei at-least-once delivery
- **Lösung**: `event_id` wird in Inbox-Tabelle gespeichert (UNIQUE constraint)
- **Idempotenz**: Duplicate Events werden erkannt und übersprungen

### Retry & Backoff
- Consumer nutzt exponential backoff bei temporären Fehlern
- Poison Messages werden nach N Retries in Dead Letter Queue verschoben

## Observability Stack

### Logging
- Strukturiertes JSON-Logging (zerolog)
- Correlation IDs: `trace_id`, `request_id`, `event_id`
- Log Levels: DEBUG (dev), INFO (prod), ERROR (alerts)

### Tracing
- OpenTelemetry für Distributed Tracing
- Spans für: HTTP requests, DB queries, Event publishing/consuming
- Export zu Jaeger/Tempo

### Metrics (Prometheus)
**HTTP Metrics**:
- `http_request_duration_seconds` (histogram)
- `http_requests_total` (counter)
- `http_errors_total` (counter)

**Messaging Metrics**:
- `outbox_backlog` (gauge)
- `outbox_publish_duration_seconds` (histogram)
- `consumer_lag_seconds` (gauge)
- `processed_events_total` (counter)
- `event_processing_errors_total` (counter)

**Database Metrics**:
- `db_query_duration_seconds` (histogram)
- `db_connections_open` (gauge)

### Alerting Rules (Beispiele)
- Outbox Backlog > 1000 für > 5min
- Consumer Lag > 60s
- Error Rate > 5%
- P95 Latency > 500ms

## Security

### Service-to-Service Authentication
- **Implementierung**: JWT-basiert mit RS256
- **Mechanismus**: Services validieren JWTs mit öffentlichem Schlüssel
- **Scope**: Minimale Permissions (Principle of Least Privilege)

### Input Validation
- Strikte Validierung aller API Inputs
- Type-safe DTOs mit Validation Tags
- Sanitization gegen Injection Attacks

### Secrets Management
- Keine Secrets in Code oder Configs
- Environment Variables für lokale Entwicklung
- Kubernetes Secrets für Deployment
- `.env.example` als Template (ohne echte Werte)

### Security Headers
- `X-Content-Type-Options: nosniff`
- `X-Frame-Options: DENY`
- `Content-Security-Policy`
- `Strict-Transport-Security`

## Deployment

### Lokale Entwicklung
- Docker Compose für alle Dependencies
- Hot Reload via Air (optional)
- Makefile für alle gängigen Tasks

### Kubernetes
- Separate Deployments für catalog-service und pricing-service
- ConfigMaps für Konfiguration
- Secrets für Credentials
- Health Checks: `/healthz` (liveness), `/readyz` (readiness)
- Resource Limits: Memory & CPU

### CI/CD
- GitHub Actions Pipeline
- Stages: lint → test → build → scan → deploy
- Security Scanning: gosec, trivy

## Technologie-Entscheidungen

Siehe ADRs in `/docs/decisions/`:
- ADR-0001: NATS JetStream als Message Broker
- ADR-0002: Outbox/Inbox Pattern für Eventual Consistency
- ADR-0003: PostgreSQL für beide Services

## Performance-Überlegungen

1. **Database Connection Pooling**: Max Connections basierend auf Load
2. **Prepared Statements**: Alle Queries nutzen Prepared Statements
3. **Indexing Strategy**: Indexes auf häufig gequeryte Felder
4. **Caching**: Redis für Hot-Path Reads in pricing-service
5. **Async Processing**: Non-blocking Event Publishing via Outbox
6. **Batch Operations**: Outbox Poller verarbeitet Events in Batches

## Monitoring & Operations

### Health Checks
- `/healthz`: Basic liveness (ist der Service alive?)
- `/readyz`: Readiness (kann der Service Traffic handeln?)
  - Checks: DB connectivity, Message Broker connection

### Runbook
Siehe `/docs/runbook.md` für:
- Common Issues & Resolutions
- Deployment Procedures
- Rollback Procedures
- Incident Response

## Skalierung

### Horizontal Scaling
- **catalog-service**: Stateless, beliebig skalierbar
- **pricing-service API**: Stateless, beliebig skalierbar
- **pricing-service Consumer**: 
  - NATS Consumer Groups für parallele Verarbeitung
  - Partition-aware Processing

### Vertical Scaling
- Resource Limits in Kubernetes anpassen
- Database Performance Tuning

### Database Scaling
- Read Replicas für Read-Heavy Workloads
- Connection Pooling Optimization
- Query Performance Monitoring
