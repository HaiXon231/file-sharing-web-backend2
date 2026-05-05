LOCAL = docker-compose.yml -f docker-compose.local.yml

# Khởi động docker cho LOCAL
docker-up:
	docker compose -f $(LOCAL) up -d --build

# Stop containers
docker-down:
	docker compose -f $(LOCAL) down

# Reset DB LOCAL
docker-reset:
	docker compose -f $(LOCAL) down -v
	docker compose -f $(LOCAL) up -d --build

# Xem logs API
docker-logs:
	docker compose logs -f api

# Chạy tất cả tests
test:
	go test ./...

# Chạy integration tests (yêu cầu Docker services đang chạy)
local-integration-test:
	docker compose -f docker-compose.test.yml up -d
	sleep 5
	go test ./test -v
	docker compose -f docker-compose.test.yml down -v

# CI test (dùng trong GitHub Actions — services được inject bởi CI)
ci-test:
	go test ./test -v -cover -coverprofile=coverage.out

# Lint: kiểm tra format code
lint:
	@UNFORMATTED=$$(gofmt -l .); \
	if [ -n "$$UNFORMATTED" ]; then \
		echo "Các file chưa được gofmt:"; \
		echo "$$UNFORMATTED"; \
		exit 1; \
	else \
		echo "Lint OK"; \
	fi

# Build
build:
	go build ./...

# Xóa build artifacts
clean:
	rm -rf bin/ coverage.out

# Tải dependencies
deps:
	go mod download
	go mod tidy

.PHONY: docker-up docker-down docker-reset docker-logs test local-integration-test ci-test lint build clean deps
