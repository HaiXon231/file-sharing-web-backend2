package test

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"testing"
	"time"

	"github.com/dath-251-thuanle/file-sharing-web-backend2/internal/domain"
	"github.com/dath-251-thuanle/file-sharing-web-backend2/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFileUploadWithStorageName(t *testing.T) {
	// Setup
	ctx := context.Background()
	fileRepo := repository.NewFileRepository(TestDB)
	userRepo := repository.NewSQLUserRepository(TestDB)

	// Create test user
	status := userRepo.FindById("11111111-1111-1111-1111-111111111111", &domain.User{})
	if status != nil {
		// Create user if doesn't exist
		_, _ = TestDB.Exec(`
			INSERT INTO users (id, username, password, email, role)
			VALUES ($1, 'testuser', 'hashedpwd', 'test@example.com', 'user')
			ON CONFLICT (id) DO NOTHING
		`, "11111111-1111-1111-1111-111111111111")
	}

	// Create test file
	testFile := &domain.File{
		Id:            "11111111-1111-1111-1111-111111111112",
		OwnerId:       stringPtr("11111111-1111-1111-1111-111111111111"),
		FileName:      "test.txt",
		StorageName:   "storage-uuid-abc123",
		FileSize:      1024,
		MimeType:      "text/plain",
		ShareToken:    "share-token-xyz",
		IsPublic:      false,
		HasPassword:   false,
		EnableTOTP:    false,
		AvailableFrom: time.Now().UTC(),
		AvailableTo:   time.Now().UTC().Add(24 * time.Hour),
		ValidityDays:  1,
		CreatedAt:     time.Now().UTC(),
	}

	// Upload file
	savedFile, status := fileRepo.CreateFile(ctx, testFile)
	require.Nil(t, status)
	assert.NotNil(t, savedFile)
	assert.Equal(t, "test.txt", savedFile.FileName)
	assert.Equal(t, "storage-uuid-abc123", savedFile.StorageName)
	assert.NotEmpty(t, savedFile.CreatedAt)
}

func TestFileDownloadUsesStorageName(t *testing.T) {
	// Setup
	ctx := context.Background()
	fileRepo := repository.NewFileRepository(TestDB)

	// Create test user
	_, _ = TestDB.Exec(`
		INSERT INTO users (id, username, password, email, role)
		VALUES ($1, 'downloader', 'hashedpwd', 'down@example.com', 'user')
		ON CONFLICT (id) DO NOTHING
	`, "22222222-2222-2222-2222-222222222221")

	// Create file with storage name
	storageName := "file-storage-456"
	testFile := &domain.File{
		Id:            "22222222-2222-2222-2222-222222222222",
		OwnerId:       stringPtr("22222222-2222-2222-2222-222222222221"),
		FileName:      "document.pdf",
		StorageName:   storageName,
		FileSize:      2048,
		MimeType:      "application/pdf",
		ShareToken:    "share-456",
		IsPublic:      true,
		HasPassword:   false,
		EnableTOTP:    false,
		AvailableFrom: time.Now().UTC(),
		AvailableTo:   time.Now().UTC().Add(24 * time.Hour),
		ValidityDays:  1,
		CreatedAt:     time.Now().UTC(),
	}

	savedFile, status := fileRepo.CreateFile(ctx, testFile)
	require.Nil(t, status)

	// Retrieve file and verify storage_name is present
	retrievedFile, status := fileRepo.GetFileByID(ctx, savedFile.Id)
	require.Nil(t, status)
	assert.NotNil(t, retrievedFile)
	assert.Equal(t, storageName, retrievedFile.StorageName)
	assert.Equal(t, "document.pdf", retrievedFile.FileName)
}

func TestFileByTokenIncludesStorageName(t *testing.T) {
	// Setup
	ctx := context.Background()
	fileRepo := repository.NewFileRepository(TestDB)

	// Create user
	_, _ = TestDB.Exec(`
		INSERT INTO users (id, username, password, email, role)
		VALUES ($1, 'token-user', 'hashedpwd', 'token@example.com', 'user')
		ON CONFLICT (id) DO NOTHING
	`, "33333333-3333-3333-3333-333333333331")

	// Create file
	shareToken := "share-token-token-123"
	storageName := "file-storage-token"
	testFile := &domain.File{
		Id:            "33333333-3333-3333-3333-333333333332",
		OwnerId:       stringPtr("33333333-3333-3333-3333-333333333331"),
		FileName:      "shared.doc",
		StorageName:   storageName,
		FileSize:      3072,
		MimeType:      "application/msword",
		ShareToken:    shareToken,
		IsPublic:      false,
		HasPassword:   false,
		EnableTOTP:    false,
		AvailableFrom: time.Now().UTC(),
		AvailableTo:   time.Now().UTC().Add(24 * time.Hour),
		ValidityDays:  1,
		CreatedAt:     time.Now().UTC(),
	}

	savedFile, status := fileRepo.CreateFile(ctx, testFile)
	require.Nil(t, status)
	assert.NotNil(t, savedFile)

	// Retrieve by share token
	retrievedFile, status := fileRepo.GetFileByToken(ctx, shareToken)
	require.Nil(t, status)
	assert.NotNil(t, retrievedFile)
	assert.Equal(t, storageName, retrievedFile.StorageName)
	assert.Equal(t, "shared.doc", retrievedFile.FileName)
	assert.Equal(t, shareToken, retrievedFile.ShareToken)
}

// Helper function to create multipart file upload request
func createMultipartRequest(t *testing.T, filename string, content []byte) (*bytes.Buffer, string) {
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile("file", filename)
	require.Nil(t, err)

	_, err = io.Copy(part, bytes.NewReader(content))
	require.Nil(t, err)

	contentType := writer.FormDataContentType()
	writer.Close()

	return body, contentType
}

// Helper to convert string to *string
func stringPtr(s string) *string {
	return &s
}
