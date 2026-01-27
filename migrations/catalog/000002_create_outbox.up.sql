-- Outbox Table für Transactional Outbox Pattern
CREATE TABLE IF NOT EXISTS outbox_events (
    id UUID PRIMARY KEY,
    event_type VARCHAR(255) NOT NULL,
    aggregate_id UUID NOT NULL,
    aggregate_type VARCHAR(100) NOT NULL,
    payload JSONB NOT NULL,
    published BOOLEAN NOT NULL DEFAULT FALSE,
    published_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    retry_count INT NOT NULL DEFAULT 0,
    last_error TEXT
);

-- Indexes für Performance
-- Wichtigster Index: unpublished events für Poller
CREATE INDEX idx_outbox_unpublished 
ON outbox_events(created_at) 
WHERE published = FALSE;

-- Index für Monitoring/Debugging
CREATE INDEX idx_outbox_aggregate 
ON outbox_events(aggregate_type, aggregate_id);

CREATE INDEX idx_outbox_event_type 
ON outbox_events(event_type);

-- Partial Index für Fehleranalyse
CREATE INDEX idx_outbox_errors 
ON outbox_events(created_at, retry_count) 
WHERE published = FALSE AND retry_count > 0;

-- Comments
COMMENT ON TABLE outbox_events IS 'Transactional Outbox für zuverlässiges Event Publishing';
COMMENT ON COLUMN outbox_events.aggregate_id IS 'ID des Aggregates (z.B. Product ID)';
COMMENT ON COLUMN outbox_events.aggregate_type IS 'Typ des Aggregates (z.B. product)';
COMMENT ON COLUMN outbox_events.payload IS 'Event Payload als JSON';
COMMENT ON COLUMN outbox_events.published IS 'TRUE wenn Event erfolgreich publiziert wurde';
COMMENT ON COLUMN outbox_events.retry_count IS 'Anzahl der Publish-Versuche';
