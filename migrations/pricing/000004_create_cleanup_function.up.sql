-- Function zum Cleanup alter Inbox Events
CREATE OR REPLACE FUNCTION cleanup_old_inbox_events()
RETURNS INT AS $$
DECLARE
    deleted_count INT;
BEGIN
    -- Lösche Inbox Events älter als 30 Tage
    DELETE FROM inbox_events
    WHERE processed_at < NOW() - INTERVAL '30 days';
    
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

COMMENT ON FUNCTION cleanup_old_inbox_events() IS 'Löscht alte verarbeitete Events (Retention 30 Tage)';
