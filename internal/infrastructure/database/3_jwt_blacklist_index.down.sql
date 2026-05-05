-- Rollback: drop jwt_blacklist indexes and cleanup function

DROP FUNCTION IF EXISTS cleanup_expired_blacklist();
DROP INDEX IF EXISTS idx_jwt_blacklist_expired_at;
DROP INDEX IF EXISTS idx_jwt_blacklist_token;
