-- Inbox Table für Idempotente Event Verarbeitung
CREATE TABLE IF NOT EXISTS inbox_events (
    event_id UUID PRIMARY KEY,
    event_type VARCHAR(255) NOT NULL,
    aggregate_id UUID NOT NULL,
    aggregate_type VARCHAR(100) NOT NULL,
    payload JSONB NOT NULL,
    processed_at TIMESTAMP NOT NULL DEFAULT NOW(),
    processing_duration_ms INT
);

-- Indexes
CREATE INDEX idx_inbox_events_processed_at ON inbox_events(processed_at);
CREATE INDEX idx_inbox_events_aggregate ON inbox_events(aggregate_type, aggregate_id);
CREATE INDEX idx_inbox_events_type ON inbox_events(event_type);

-- Comments
COMMENT ON TABLE inbox_events IS 'Inbox Pattern für idempotente Event-Verarbeitung';
COMMENT ON COLUMN inbox_events.event_id IS 'Deduplizierungs-Key (UNIQUE verhindert Duplicate Processing)';
COMMENT ON COLUMN inbox_events.processing_duration_ms IS 'Verarbeitungszeit in Millisekunden für Monitoring';
