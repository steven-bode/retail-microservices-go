# ADR-0002: Outbox/Inbox Pattern

**Status**: Akzeptiert  
**Datum**: 2024-12-18  
**Autor**: Backend Team

## Problem

Klassisches Dual Write Problem:
```
Transaction:
1. INSERT INTO products ...  ✓
2. Publish Event to NATS     ✗ (Network failure)
```
→ Datenbank aktualisiert, aber kein Event → Inkonsistenz

Außerdem: NATS garantiert at-least-once delivery → Events können mehrfach kommen → Consumer muss idempotent sein.

## Lösung

**Outbox Pattern** für Publishing + **Inbox Pattern** für Consumption.

## Outbox Pattern

### Wie es funktioniert

1. Business Transaction schreibt in DB + Outbox Table (in einer TX):
```sql
BEGIN;
  INSERT INTO products ...;
  INSERT INTO outbox_events (event_type, payload) VALUES ...;
COMMIT;
```

2. Background Poller holt unpublished Events und publiziert sie:
```go
// Poller läuft alle 100ms
events := db.Query("SELECT * FROM outbox_events WHERE published=false LIMIT 100")
for _, event := range events {
    if err := nats.Publish(event); err == nil {
        db.Update("UPDATE outbox_events SET published=true WHERE id=?", event.ID)
    }
}
```

### Garantien

- At-least-once Publishing (Poller retry bei Fehler)
- Events werden in Reihenfolge publiziert (ORDER BY created_at)
- Atomic: Event existiert nur wenn Business TX committed

## Inbox Pattern

### Wie es funktioniert

Consumer prüft zuerst ob Event schon verarbeitet wurde:

```go
func HandleEvent(event Event) error {
    tx.Begin()
    
    // Idempotency Check
    if exists := tx.QueryRow("SELECT 1 FROM inbox_events WHERE event_id=?", event.ID); exists {
        return nil  // Already processed
    }
    
    // Business Logic
    tx.Update("product_snapshots", ...)
    
    // Record in Inbox
    tx.Insert("inbox_events", event.ID, ...)
    
    tx.Commit()
}
```

### Garantien

- Idempotenz: Duplicate Events werden erkannt (UNIQUE constraint)
- At-most-once Processing: Jedes Event wird max. einmal verarbeitet

## Warum nicht andere Patterns?

**2-Phase Commit**: Zu komplex, Single Point of Failure

**Saga Pattern**: Overkill für unsere einfachen Flows

**Direct Publishing**: Dual Write Problem, keine Garantien

**CDC (Change Data Capture)**: Würde Debezium benötigen, zu komplex für unsere Scale

## Trade-offs

**Vorteile:**
- Zuverlässige Event Delivery
- Idempotente Consumers
- Eventual Consistency mit Garantien
- Auditability (Event History in Tables)

**Nachteile:**
- Latency durch Polling (~100-200ms worst-case)
- Zusätzlicher Storage
- Background Workers nötig

## Performance

- Outbox Poller: ~10 QPS (SELECT + UPDATE Batch)
- Inbox Check: +1 SELECT pro Event
- Mit Indexes: negligible Impact

Storage Growth:
- Outbox: Cleanup nach 7 Tagen (TODO: implementieren)
- Inbox: Retention nach 30 Tagen

## Implementierung

Outbox Poller Config:
- Poll Interval: 100ms (aktuell hardcoded, sollte konfigurierbar sein)
- Batch Size: 100 events
- Max Retries: 3

Monitoring:
- `outbox_backlog`: Anzahl unpublished events
- `outbox_publish_errors_total`: Fehlerrate
- Alert wenn Backlog > 1000 für > 5min

## Review

Nach 3 Monaten Production:
- Ist Latency akzeptabel?
- Performance-Probleme?
- Sollten wir auf CDC umsteigen?

## Notizen

- Outbox Cleanup Function ist in Migration vorhanden, aber noch nicht als Cron Job eingerichtet
- Poller Interval sollte aus Config kommen (siehe TODO.md)
