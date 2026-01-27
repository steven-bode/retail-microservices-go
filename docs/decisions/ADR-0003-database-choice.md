# ADR-0003: PostgreSQL für beide Services

**Status**: Akzeptiert  
**Datum**: 2024-12-10  
**Autor**: Backend Team

## Kontext

Beide Services brauchen Persistenz:
- catalog-service: Transactional Writes (Products, Outbox)
- pricing-service: Read Model (Product Snapshots, Price Rules, Inbox)

## Entscheidung

**PostgreSQL** für beide Services, aber **separate Datenbanken**:
- `catalog_db` für catalog-service
- `pricing_db` für pricing-service

## Warum PostgreSQL?

**Hauptgründe:**
- JSONB für Event Payloads (sehr praktisch)
- Robuste Transaktionen (ACID)
- Team hat Erfahrung damit
- Gute Go Driver (pgx) mit Connection Pooling
- Bewährt in Production

**Features die wir nutzen:**
- JSONB für flexible Event Payloads
- Foreign Keys für Referential Integrity
- Indexes für Performance
- Connection Pooling (pgx)

## Warum nicht MySQL?

- Kein JSONB (nur JSON mit schlechterer Performance)
- Team Preference für PostgreSQL
- Transaktionales Verhalten historisch problematischer

## Warum nicht MongoDB?

- Overkill für unsere Use Cases
- Transaktionen über Documents komplexer
- Team hat weniger Erfahrung
- Eventual Consistency Issues in Cluster

## Separate Databases

**Database per Service Pattern** - Best Practice in Microservices.

Vorteile:
- Service Autonomy (unabhängige Deployments)
- Failure Isolation
- Technology Flexibility (könnte später unterschiedliche DBs nutzen)

**Wichtig**: Keine Foreign Keys über Database-Grenzen!

## Optional: Redis Cache

Für pricing-service könnte Redis für Hot Reads sinnvoll sein, aber:
- Erstmal ohne implementieren
- Evaluieren nach Load Tests
- Cache Invalidation ist komplex

## Performance

**Catalog Service:**
- Write-Heavy
- Connection Pool: 50 Connections (aktuell hardcoded)

**Pricing Service:**
- Read-Heavy
- Connection Pool: 50 Connections
- Optional: Read Replicas später

## Capacity Planning

- Kleine/Medium Scale: Single PostgreSQL Instance
- Large Scale: Master + Read Replicas für pricing-service

## Implementierung

Connection Pool Settings:
```go
config.MaxConns = 50
config.MinConns = 10
config.MaxConnLifetime = time.Hour
```
TODO: Diese sollten aus Config kommen, nicht hardcoded sein.

Migrations: golang-migrate (aber lokal nicht installiert, daher manuell via docker exec)

## Monitoring

- Active Connections
- Query Duration (P95, P99)
- Cache Hit Ratio
- Deadlocks

Alerts:
- Connection Pool Exhaustion
- Slow Queries (> 1s)

## Review

Nach 6 Monaten:
- Performance ausreichend?
- Skalierungs-Probleme?
- Read Replicas nötig?
- Redis Cache nötig?

## Notizen

- Connection Pool Settings sind aktuell hardcoded - sollte konfigurierbar sein
- Migrations werden aktuell manuell ausgeführt (migrate tool nicht lokal installiert)
- pg_stat_statements Extension wäre für Monitoring sinnvoll (noch nicht aktiviert)
