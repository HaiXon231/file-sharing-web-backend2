# Task 1 Completion Summary

## ✅ Thực hiện hoàn tất (5/5/2026)

### 1. Migration Files (SQL)
- ✅ `internal/infrastructure/database/2_add_storage_and_session_timestamp.up.sql`
  - ADD COLUMN `storage_name VARCHAR(255)` to `files`
  - ADD COLUMN `created_at TIMESTAMPTZ DEFAULT now()` to `usersloginsession`
  
- ✅ `internal/infrastructure/database/2_add_storage_and_session_timestamp.down.sql`
  - DROP COLUMN `storage_name` from `files`
  - DROP COLUMN `created_at` from `usersloginsession`

### 2. Code Changes (Go)

#### Domain Changes
- ✅ `internal/domain/user.go`
  - Added `CreatedAt time.Time` to `UsersLoginSession` struct
  - Added `import "time"`

#### Repository Changes
- ✅ `internal/repository/user_repository.go`
  - `FindByCId()`: Changed from `SELECT *` to `SELECT id, cid, created_at` (explicit columns)
  - `AddTimestamp()`: Insert `created_at = now()` on each call
  - Removed brittle column order coupling

- ✅ `internal/repository/file_repository.go`
  - `CreateFile()`: Added `storage_name` parameter to INSERT query
  - `GetFileByID()`: Added `storage_name` to SELECT (explicit columns)
  - `GetFileByToken()`: Added `storage_name` to SELECT (explicit columns)
  - Maps disk filename (UUID) to original filename display

#### Service Changes
- ✅ `internal/service/auth_service.go`
  - Added `import "time"`
  - `LoginTOTP()`: Replaced UUID timestamp TTL check with explicit `time.Sub()`
    - Old: `uuid.Parse(cid).Time()` + `uuid.GetTime()` (fragile, 100ns ticks)
    - New: `sess.CreatedAt` from database (clear, standard time.Duration)
    - TTL: 5 minutes (`age > 5*time.Minute`)
  - Removed 3 lines of UUID time manipulation logic

### 3. Test Files

- ✅ `test/migration_test.go`
  - `TestMigrationFilesContainColumns`: Verify migration UP file has `storage_name` and `created_at`

- ✅ `test/auth_integration_test.go` (new)
  - `TestAuthLoginFlow`: Simple login without TOTP
  - `TestAuthLoginTOTPFlow`: Login → CID issued with `created_at`, verify TTL stored
  - `TestAuthLoginTOTPExpiration`: Simulate TTL expiry (set `created_at` to 6 min ago)

- ✅ `test/file_integration_test.go` (new)
  - `TestFileUploadWithStorageName`: Upload saves `storage_name` to DB
  - `TestFileDownloadUsesStorageName`: Retrieve file by ID, verify `storage_name`
  - `TestFileByTokenIncludesStorageName`: Retrieve by share token, verify `storage_name`

- ✅ `test/setup_test.go`
  - Updated `setupEnv()` to use docker-compose test database:
    - `DATABASE_URL`: `postgres://tester:testpass@localhost:5433/fileshare_test`
    - `REDIS_URL`: `redis://localhost:6380/0`
  - Auto-populated from env or set defaults on first run

### 4. Infrastructure

- ✅ `docker-compose.test.yml`
  - Service `db`: PostgreSQL 15 (port 5433)
  - Service `redis`: Redis 7 (port 6380)
  - Healthchecks for both services
  - Networks and volumes configured

- ✅ `TEST_GUIDE.md`
  - Instructions to start Docker Compose
  - Commands to run migration tests, auth tests, file tests
  - Environment variables documented
  - Cleanup instructions

## 📊 Files Modified / Created

### Created (10 files)
1. `internal/infrastructure/database/2_add_storage_and_session_timestamp.up.sql`
2. `internal/infrastructure/database/2_add_storage_and_session_timestamp.down.sql`
3. `test/auth_integration_test.go`
4. `test/file_integration_test.go`
5. `test/migration_test.go` (updated)
6. `docker-compose.test.yml`
7. `TEST_GUIDE.md`
8. `COMMIT_TASK1.sh`
9. `COMMIT_TASK1.bat`

### Modified (5 files)
1. `internal/domain/user.go` — Added `CreatedAt` field + `import "time"`
2. `internal/repository/user_repository.go` — Explicit columns + `created_at` handling
3. `internal/service/auth_service.go` — TTL check via `created_at` instead of UUID timestamp
4. `internal/repository/file_repository.go` — Include `storage_name` in queries
5. `test/setup_test.go` — Updated DB connection for docker-compose

## 🚀 Cách chạy tests (local)

```bash
# 1. Khởi động containers
docker compose -f docker-compose.test.yml up -d
sleep 5

# 2. Chạy tests
go test ./test -v

# 3. Dọn dẹp
docker compose -f docker-compose.test.yml down -v
```

## ✨ Key Improvements

| Trước | Sau |
|-------|-----|
| `SELECT *` với `row.Scan(id, cid)` — fragile column order | `SELECT id, cid, created_at` — explicit, safe |
| UUID.Time() + UUID.GetTime() để check TTL (100ns ticks) | `time.Now().Sub(session.CreatedAt)` — simple, standard |
| `storage_name` không tồn tại trong DB | `storage_name` lưu UUID, tách khỏi `name` |
| Không có tests cho migrations | Migration + integration tests cho auth/file |
| Không có test env (docker) | `docker-compose.test.yml` ready to use |

## 📝 Commit Message (để paste vào git)

File `COMMIT_TASK1.bat` hoặc `COMMIT_TASK1.sh` chứa message đầy đủ.

Run từ PowerShell hoặc bash:
```bash
.\COMMIT_TASK1.bat    # Windows
./COMMIT_TASK1.sh     # Linux/macOS
```

Hoặc commit thủ công:
```bash
git add .
git commit -m "feat(task-1): implement storage_name + session TTL with created_at

[... full message from COMMIT_TASK1.bat ...]"
```

## ⏭️ Tiếp theo: Task 2 - JWT Hardening

- Require `JWT_SECRET_KEY` env var (fail-fast if missing)
- Document key rotation steps in `config/config.go` + `README.md`
- Add tests: JWT secret validation
