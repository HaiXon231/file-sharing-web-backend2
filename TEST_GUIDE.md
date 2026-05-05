# Hướng dẫn chạy tests

## Yêu cầu
- Go 1.21+
- Docker & Docker Compose
- Postgres 15
- Redis 7

## Khởi động môi trường test

```bash
# Khởi động DB + Redis containers (từ docker-compose.test.yml)
docker compose -f docker-compose.test.yml up -d

# Chờ services sẵn sàng (~5 giây)
sleep 5
```

## Chạy unit tests

```bash
# Chạy all tests
go test ./test -v

# Chạy riêng migration tests
go test ./test -run TestMigration -v

# Chạy riêng auth integration tests
go test ./test -run TestAuth -v

# Chạy riêng file integration tests
go test ./test -run TestFile -v
```

## Dọn dẹp

```bash
# Tắt containers và xóa volumes
docker compose -f docker-compose.test.yml down -v
```

## Environment Variables

Tự động thiết lập khi chạy tests (từ `test/setup_test.go`):
- `DATABASE_URL`: `postgres://tester:testpass@localhost:5433/fileshare_test?sslmode=disable`
- `REDIS_URL`: `redis://localhost:6380/0`
- `JWT_SECRET_KEY`: `test_secret_key_that_is_32_chars_long`
- `SERVER_PORT`: `9999`

## Các bài test chính

1. **migration_test.go**
   - Kiểm tra migration files chứa `storage_name` và `created_at`

2. **auth_integration_test.go**
   - `TestAuthLoginFlow`: Login đơn giản (không TOTP)
   - `TestAuthLoginTOTPFlow`: Login với TOTP, CID được tạo với `created_at`
   - `TestAuthLoginTOTPExpiration`: Kiểm tra TTL expiration (5 phút)

3. **file_integration_test.go**
   - `TestFileUploadWithStorageName`: Upload file lưu `storage_name` vào DB
   - `TestFileDownloadUsesStorageName`: Download dùng `storage_name` từ DB
   - `TestFileByTokenIncludesStorageName`: Share token lookup có `storage_name`

## Ghi chú

- Tests chạy trên Docker Compose Postgres test container (port 5433)
- Migrations được chạy tự động trong `TestMain()`
- Mỗi test có thể access `TestDB` global và `TestApp` global từ `setup_test.go`
