#!/bin/bash
# Commit script for Task 1 completion
# Run this in PowerShell or bash from the repo root

cd "$(dirname "$0")" || exit

# Stage all changes
git add .

# Commit with comprehensive message
git commit -m "feat(task-1): implement storage_name + session TTL with created_at

Migration & Schema:
- Add migration 2: storage_name (files), created_at (usersloginsession)
- Explicit column SELECT/INSERT to avoid fragile coupling

Code Changes:
- internal/domain/user.go: Add CreatedAt to UsersLoginSession
- internal/repository/user_repository.go: 
  * FindByCId: SELECT id, cid, created_at (explicit columns)
  * AddTimestamp: INSERT created_at = now() on each login attempt
- internal/service/auth_service.go:
  * LoginTOTP: Check TTL using created_at (5 minutes) instead of UUID timestamp
  * Replace brittle UUID.Time() logic with simple time.Sub()
- internal/repository/file_repository.go:
  * CreateFile, GetFileByID, GetFileByToken: Include storage_name in queries
  * Enable backend-agnostic file mapping (disk name != display name)

Tests:
- test/migration_test.go: Verify migration files contain columns
- test/auth_integration_test.go: Login flow, TOTP CID + TTL expiry
- test/file_integration_test.go: Upload/download with storage_name
- test/setup_test.go: Updated DB config for docker-compose.test.yml

Infrastructure:
- docker-compose.test.yml: Postgres 15 (port 5433) + Redis 7 (port 6380)
- TEST_GUIDE.md: Instructions to run tests locally

Before merging:
  docker compose -f docker-compose.test.yml up -d
  sleep 5
  go test ./test -v
  docker compose -f docker-compose.test.yml down -v"

# Show result
if [ $? -eq 0 ]; then
  echo "✓ Committed successfully to main"
  git log --oneline -1
else
  echo "✗ Commit failed"
  exit 1
fi
