-- Function zum Cleanup alter Outbox Events
-- Wird via Cron oder periodischem Task aufgerufen
CREATE OR REPLACE FUNCTION cleanup_old_outbox_events()
RETURNS INT AS $$
DECLARE
    deleted_count INT;
BEGIN
    -- Lösche publizierte Events älter als 7 Tage
    DELETE FROM outbox_events
    WHERE published = TRUE
      AND published_at < NOW() - INTERVAL '7 days';
    
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION cleanup_old_outbox_events() IS 'Löscht alte publizierte Events (Retention 7 Tage)';
