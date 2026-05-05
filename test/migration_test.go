package test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMigrationFilesContainColumns(t *testing.T) {
	// Build path relative to project root (go test ./test runs from project root)
	upPath := filepath.Join("..", "internal", "infrastructure", "database", "2_add_storage_and_session_timestamp.up.sql")

	// If file not found at relative path, try absolute from working directory
	if _, err := os.Stat(upPath); err != nil {
		upPath = filepath.Join("internal", "infrastructure", "database", "2_add_storage_and_session_timestamp.up.sql")
	}

	b, err := os.ReadFile(upPath)
	if err != nil {
		t.Fatalf("failed to read migration file: %v", err)
	}
	s := string(b)

	if !strings.Contains(s, "storage_name") {
		t.Fatalf("migration %s missing 'storage_name'", upPath)
	}
	if !strings.Contains(s, "created_at") {
		t.Fatalf("migration %s missing 'created_at'", upPath)
	}
}
