# ADR-0001: NATS JetStream als Message Broker

## Kontext

Wir brauchen einen Message Broker für die Kommunikation zwischen catalog-service und pricing-service. Hauptanforderungen:

- At-least-once delivery
- Consumer Groups für Skalierung
- Message Persistence
- Einfaches lokales Setup
- Production-ready

Alternativen: NATS JetStream, Kafka, RabbitMQ, AWS SQS

## Entscheidung

**NATS JetStream** wird verwendet.

## Warum NATS?

Hauptgrund: Einfachheit. Kafka ist für unseren Use Case zu komplex.

**Vorteile:**
- Single binary, kein ZooKeeper nötig
- Lokale Entwicklung: Docker Container mit ~50MB
- Go-native Client, sehr gute API
- Sub-millisecond Latency
- Consumer Groups funktionieren out-of-the-box
- Stream Persistence mit Retention Policies

**Nachteile:**
- Kleineres Ecosystem als Kafka
- Weniger Enterprise Adoption
- Streaming Features weniger ausgereift

## Warum nicht Kafka?

Kafka wäre definitiv möglich, aber:
- Operational Overhead (ZooKeeper/KRaft)
- JVM-basiert, höherer Memory-Verbrauch
- Für unsere einfachen Event-Flows ist es overkill
- Lokale Entwicklung ist komplexer

Wir haben keine komplexen Stream Processing Requirements - wir brauchen einfach nur zuverlässige Event Distribution.

## Warum nicht RabbitMQ?

RabbitMQ ist mehr Message Queue als Stream. Replay-Fähigkeit ist nicht nativ vorhanden, und für High-Throughput Streaming ist es nicht optimal.

## Trade-offs

**Was wir gewinnen:**
- Einfacheres Setup und Operations
- Schnelleres Onboarding für neue Entwickler
- Niedrigere Infrastruktur-Kosten

**Was wir aufgeben:**
- Kafka's großes Ecosystem
- Komplexe Stream Processing Capabilities

## Implementierung

Wir abstrahieren den Messaging-Layer in `/internal/platform/messaging`, sodass ein Wechsel zu Kafka später möglich bleibt (falls nötig).

## Review

Nach 6 Monaten Production Usage evaluieren:
- Performance ausreichend?
- Operational Issues?
- Neue Requirements die NATS nicht abdeckt?

## Notizen

- NATS Stream wird automatisch beim Start erstellt (siehe `nats_client.go`)
- Monitoring via Prometheus Exporter funktioniert gut
- TODO: Performance Benchmarks dokumentieren
