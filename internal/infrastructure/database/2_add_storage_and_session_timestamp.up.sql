-- Migration: add storage_name to files and created_at to usersloginsession
-- Adds nullable/DEFAULT columns to avoid downtime

ALTER TABLE files
  ADD COLUMN IF NOT EXISTS storage_name VARCHAR(255);

ALTER TABLE usersloginsession
  ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ DEFAULT now();

-- Optional: create an index for usersloginsession.created_at if needed for TTL queries
-- CREATE INDEX IF NOT EXISTS idx_usersloginsession_created_at ON usersloginsession(created_at);
