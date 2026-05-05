-- Migration: add index on jwt_blacklist.token for fast lookup
-- and add cleanup for expired tokens via a scheduled approach

-- Fast lookup index for blacklist checks (called on every authenticated request)
CREATE INDEX IF NOT EXISTS idx_jwt_blacklist_token ON jwt_blacklist(token);

-- Index on expired_at to efficiently purge expired entries
CREATE INDEX IF NOT EXISTS idx_jwt_blacklist_expired_at ON jwt_blacklist(expired_at);

-- Admin cleanup function: delete expired blacklist entries
-- Call periodically (e.g., via cron or admin endpoint)
CREATE OR REPLACE FUNCTION cleanup_expired_blacklist()
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    DELETE FROM jwt_blacklist WHERE expired_at < NOW();
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;
