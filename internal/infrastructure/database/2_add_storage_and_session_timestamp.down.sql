-- Rollback for migration 2_add_storage_and_session_timestamp

ALTER TABLE files
  DROP COLUMN IF EXISTS storage_name;

ALTER TABLE usersloginsession
  DROP COLUMN IF EXISTS created_at;

-- Optionally drop index
-- DROP INDEX IF EXISTS idx_usersloginsession_created_at;
