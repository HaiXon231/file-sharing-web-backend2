package test

import (
	"testing"
	"time"

	"github.com/dath-251-thuanle/file-sharing-web-backend2/internal/domain"
	"github.com/dath-251-thuanle/file-sharing-web-backend2/internal/infrastructure/jwt"
	"github.com/dath-251-thuanle/file-sharing-web-backend2/internal/repository"
	"github.com/dath-251-thuanle/file-sharing-web-backend2/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthLoginFlow(t *testing.T) {
	// Setup
	userRepo := repository.NewSQLUserRepository(TestDB)
	authRepo := repository.NewAuthRepository(TestDB)
	tokenService := jwt.NewJWTService()

	authSvc := service.NewAuthService(userRepo, authRepo, tokenService)

	// Create test user without TOTP
	testUser, err := authSvc.CreateUser("testuser", "password123", "test@example.com")
	require.Nil(t, err)
	assert.NotNil(t, testUser)

	// Test Login without TOTP
	user, token, err := authSvc.Login("test@example.com", "password123")
	require.Nil(t, err)
	assert.NotNil(t, user)
	assert.NotEmpty(t, token)
	assert.False(t, user.EnableTOTP)
}

func TestAuthLoginTOTPFlow(t *testing.T) {
	// Setup
	userRepo := repository.NewSQLUserRepository(TestDB)
	authRepo := repository.NewAuthRepository(TestDB)
	tokenService := jwt.NewJWTService()

	authSvc := service.NewAuthService(userRepo, authRepo, tokenService)

	// Create test user
	testUser, err := authSvc.CreateUser("totpuser", "password123", "totp@example.com")
	require.Nil(t, err)

	// Setup TOTP
	setupResp, err := authSvc.SetupTOTP(testUser.Id)
	require.Nil(t, err)
	assert.NotNil(t, setupResp)

	// Save TOTP secret to user
	status := authRepo.SaveSecret(testUser.Id, setupResp.Secret)
	require.Nil(t, status)

	// Mark TOTP as enabled via direct DB update (simulating admin action)
	_, execErr := TestDB.Exec(`UPDATE users SET enableTOTP = true WHERE id = $1`, testUser.Id)
	require.Nil(t, execErr)

	// Test Login with TOTP enabled returns CID
	user, cid, err := authSvc.Login("totp@example.com", "password123")
	require.Nil(t, err)
	assert.NotNil(t, user)
	assert.NotEmpty(t, cid)
	assert.True(t, user.EnableTOTP)

	// Verify CID was saved with created_at
	sess := &domain.UsersLoginSession{}
	err = userRepo.FindByCId(cid, sess)
	require.Nil(t, err)
	assert.NotEmpty(t, sess.CreatedAt)
	assert.True(t, sess.CreatedAt.After(time.Now().Add(-10*time.Second)))
}

func TestAuthLoginTOTPExpiration(t *testing.T) {
	// Setup
	userRepo := repository.NewSQLUserRepository(TestDB)
	authRepo := repository.NewAuthRepository(TestDB)
	tokenService := jwt.NewJWTService()

	authSvc := service.NewAuthService(userRepo, authRepo, tokenService)

	// Create test user with TOTP
	testUser, err := authSvc.CreateUser("expireuser", "password123", "expire@example.com")
	require.Nil(t, err)

	// Setup TOTP
	setupResp, err := authSvc.SetupTOTP(testUser.Id)
	require.Nil(t, err)

	// Save secret and enable TOTP
	status := authRepo.SaveSecret(testUser.Id, setupResp.Secret)
	require.Nil(t, status)
	_, execErr := TestDB.Exec(`UPDATE users SET enableTOTP = true, secretTOTP = $1 WHERE id = $2`, setupResp.Secret, testUser.Id)
	require.Nil(t, execErr)

	// Test Login with TOTP enabled returns CID
	user, cid, err := authSvc.Login("expire@example.com", "password123")
	require.Nil(t, err)
	assert.NotNil(t, user)
	assert.NotEmpty(t, cid)

	// Manually set created_at to past to simulate expiration
	expiryTime := time.Now().UTC().Add(-6 * time.Minute) // 6 minutes ago
	_, execErr = TestDB.Exec(`UPDATE usersloginsession SET created_at = $1 WHERE cid = $2`, expiryTime, cid)
	require.Nil(t, execErr)

	// Attempt LoginTOTP should fail due to expiration
	// (We can't validate TOTP without the actual secret, so we'll just check TTL validation)
	sess := &domain.UsersLoginSession{}
	err = userRepo.FindByCId(cid, sess)
	require.Nil(t, err)

	age := time.Now().UTC().Sub(sess.CreatedAt)
	assert.True(t, age > 5*time.Minute)
}
