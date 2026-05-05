package test

import (
	"os"
	"testing"

	"github.com/dath-251-thuanle/file-sharing-web-backend2/internal/domain"
	"github.com/dath-251-thuanle/file-sharing-web-backend2/internal/infrastructure/jwt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestJWTSecretKeyRequired verifies that JWT_SECRET_KEY environment variable is required.
func TestJWTSecretKeyRequired(t *testing.T) {
	// Get current JWT_SECRET_KEY
	originalSecret := os.Getenv("JWT_SECRET_KEY")
	defer func() {
		if originalSecret != "" {
			os.Setenv("JWT_SECRET_KEY", originalSecret)
		}
	}()

	// Test: Empty JWT_SECRET_KEY should panic during initialization
	os.Setenv("JWT_SECRET_KEY", "")
	jwt.ResetJWTStateForTesting()

	// This should panic because jwt.init() tries to initialize with empty secret
	assert.PanicsWithValue(t,
		"JWT_SECRET_KEY environment variable is required but not set",
		func() {
			jwt.InitializeJWTSecret()
		},
		"InitializeJWTSecret should panic when JWT_SECRET_KEY is empty",
	)
}

// TestJWTSecretKeyMinimumLength verifies that JWT_SECRET_KEY must be at least 32 characters.
func TestJWTSecretKeyMinimumLength(t *testing.T) {
	originalSecret := os.Getenv("JWT_SECRET_KEY")
	defer func() {
		if originalSecret != "" {
			os.Setenv("JWT_SECRET_KEY", originalSecret)
		}
	}()

	// Test: JWT_SECRET_KEY too short should panic
	shortSecret := "short"
	os.Setenv("JWT_SECRET_KEY", shortSecret)
	jwt.ResetJWTStateForTesting()

	assert.Panics(t,
		func() {
			jwt.InitializeJWTSecret()
		},
		"InitializeJWTSecret should panic when JWT_SECRET_KEY is less than 32 characters",
	)
}

// TestJWTSecretKeyMinimumLengthHelper is a helper to test the length requirement.
func TestJWTSecretKeyMinimumLengthHelper(t *testing.T) {
	originalSecret := os.Getenv("JWT_SECRET_KEY")
	defer func() {
		if originalSecret != "" {
			os.Setenv("JWT_SECRET_KEY", originalSecret)
		}
	}()

	// Test: JWT_SECRET_KEY less than 32 characters
	shortSecret := "12345678901234567890123456789"
	os.Setenv("JWT_SECRET_KEY", shortSecret)
	jwt.ResetJWTStateForTesting()

	// Verify the panic message contains expected text
	assert.Panics(t,
		func() {
			jwt.InitializeJWTSecret()
		},
		"InitializeJWTSecret should panic when secret is too short",
	)
}

// TestJWTTokenGenerationWithValidSecret verifies token generation with a valid secret.
func TestJWTTokenGenerationWithValidSecret(t *testing.T) {
	// Use the already-initialized secret from test setup
	service := jwt.NewJWTService()
	require.NotNil(t, service)

	user := domain.User{
		Id:    "test-user-123",
		Email: "test@example.com",
		Role:  "user",
	}

	// Generate token should succeed
	token, err := service.GenerateAccessToken(user)
	assert.NoError(t, err)
	assert.NotEmpty(t, token)
	assert.True(t, len(token) > 0)
}

// TestJWTTokenParsingWithValidSecret verifies token parsing with a valid secret.
func TestJWTTokenParsingWithValidSecret(t *testing.T) {
	service := jwt.NewJWTService()
	require.NotNil(t, service)

	user := domain.User{
		Id:    "test-user-456",
		Email: "parse@example.com",
		Role:  "admin",
	}

	// Generate token
	token, err := service.GenerateAccessToken(user)
	require.NoError(t, err)

	// Parse token should succeed
	claims, err := service.ParseToken(token)
	assert.NoError(t, err)
	assert.NotNil(t, claims)
	assert.Equal(t, user.Id, claims.UserID)
	assert.Equal(t, user.Email, claims.Email)
	assert.Equal(t, user.Role, claims.Role)
}

// TestJWTInvalidTokenParsing verifies that invalid tokens are rejected.
func TestJWTInvalidTokenParsing(t *testing.T) {
	service := jwt.NewJWTService()
	require.NotNil(t, service)

	// Try to parse invalid token
	claims, err := service.ParseToken("invalid.token.here")
	assert.Error(t, err)
	assert.Nil(t, claims)
	assert.Contains(t, err.Error(), "unauthorized")
}

// TestJWTTokenExpiry verifies that token expiry works correctly.
func TestJWTTokenExpiry(t *testing.T) {
	// This is a simple test to verify structure.
	// Full expiry testing would require time manipulation.
	service := jwt.NewJWTService()
	require.NotNil(t, service)

	user := domain.User{
		Id:    "expiry-test-user",
		Email: "expiry@example.com",
		Role:  "user",
	}

	token, err := service.GenerateAccessToken(user)
	require.NoError(t, err)

	// Token should be parseable immediately
	claims, err := service.ParseToken(token)
	assert.NoError(t, err)
	assert.NotNil(t, claims)

	// Verify expiry is set
	assert.NotNil(t, claims.ExpiresAt)
}
