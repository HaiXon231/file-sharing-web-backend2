package jwt

import (
	"fmt"
	"os"
	"time"

	"github.com/dath-251-thuanle/file-sharing-web-backend2/internal/domain"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JWTService struct {
	secretKey []byte
}

type Claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

var jwtSecretKey []byte
var jwtInitialized bool

const (
	AccessTokenTTL = time.Minute * 30
)

func init() {
	// Note: JWT_SECRET_KEY validation happens on first service creation
	// This allows tests to set the env var before service initialization
}

// InitializeJWTSecret loads and validates JWT_SECRET_KEY from environment.
// Panics if JWT_SECRET_KEY is not set or is empty.
func InitializeJWTSecret() {
	if jwtInitialized {
		return // Already initialized
	}

	secret := os.Getenv("JWT_SECRET_KEY")
	if secret == "" {
		panic("JWT_SECRET_KEY environment variable is required but not set")
	}

	if len(secret) < 32 {
		panic(fmt.Sprintf("JWT_SECRET_KEY must be at least 32 characters long (current: %d)", len(secret)))
	}

	jwtSecretKey = []byte(secret)
	jwtInitialized = true
}

func NewJWTService() TokenService {
	// Validate JWT_SECRET_KEY on first service creation
	InitializeJWTSecret()

	return &JWTService{
		secretKey: jwtSecretKey,
	}
}

func (js *JWTService) GenerateAccessToken(user domain.User) (string, error) {
	// Implement token generation logic here
	claims := &Claims{
		UserID: user.Id,
		Email:  user.Email,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.New().String(),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(AccessTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "file-sharing",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(js.secretKey)
}

func (js *JWTService) ParseToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return js.secretKey, nil
	})
	if err != nil {
		return nil, NewUnauthorizedError("Invalid token")
	}
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	} else {
		return nil, NewUnauthorizedError("Invalid token")
	}
}

// NewUnauthorizedError creates an unauthorized error for invalid tokens.
func NewUnauthorizedError(message string) error {
	return fmt.Errorf("unauthorized: %s", message)
}

// ResetJWTStateForTesting resets the initialized state. Should only be used in tests.
func ResetJWTStateForTesting() {
	jwtInitialized = false
	jwtSecretKey = nil
}
