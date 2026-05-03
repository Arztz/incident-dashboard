package services

import (
	"testing"
	"time"

	"incident-dashboard/internal/models"

	"github.com/google/uuid"
)

// =============================================================================
// AUTH SERVICE TESTS
// =============================================================================

func TestAuthService_HashPassword(t *testing.T) {
	service := NewAuthService("test-secret-key")

	tests := []struct {
		name     string
		password string
	}{
		{"simple password", "password123"},
		{"complex password", "P@ssw0rd!#$%^&*()"},
		{"long password", "this is a very long password that should still work with bcrypt"},
		{"unicode password", "пароль密码パスワード"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash, err := service.HashPassword(tt.password)
			if err != nil {
				t.Fatalf("HashPassword() error = %v", err)
			}
			if hash == "" {
				t.Error("HashPassword() returned empty hash")
			}
			if hash == tt.password {
				t.Error("HashPassword() returned unhashed password")
			}
			// Hash should be bcrypt format
			if len(hash) < 50 {
				t.Errorf("HashPassword() hash too short: %d bytes", len(hash))
			}
		})
	}
}

func TestAuthService_CheckPassword(t *testing.T) {
	service := NewAuthService("test-secret-key")

	password := "securePassword123!"
	hash, err := service.HashPassword(password)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}

	tests := []struct {
		name     string
		password string
		want     bool
	}{
		{"correct password", password, true},
		{"wrong password", "wrongPassword", false},
		{"empty password", "", false},
		{"case sensitive", "SECUREPASSWORD123!", false},
		{"missing character", "securePassword12", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := service.CheckPassword(tt.password, hash); got != tt.want {
				t.Errorf("CheckPassword() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAuthService_GenerateAndValidateToken(t *testing.T) {
	secret := "test-secret-key-256-bits-long-key"
	service := NewAuthService(secret)

	user := &models.User{
		ID:    uuid.New(),
		Email: "test@example.com",
		Role:  "user",
	}

	// Generate token
	token, err := service.GenerateToken(user)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}
	if token == "" {
		t.Fatal("GenerateToken() returned empty token")
	}

	// Token should be a valid JWT format (header.payload.signature)
	parts := 0
	for i := 0; i < len(token); i++ {
		if token[i] == '.' {
			parts++
		}
	}
	if parts != 2 {
		t.Errorf("GenerateToken() token should have 2 dots, got %d", parts)
	}

	// Validate token
	claims, err := service.ValidateToken(token)
	if err != nil {
		t.Fatalf("ValidateToken() error = %v", err)
	}

	if claims.UserID != user.ID.String() {
		t.Errorf("ValidateToken() UserID = %v, want %v", claims.UserID, user.ID.String())
	}
	if claims.Email != user.Email {
		t.Errorf("ValidateToken() Email = %v, want %v", claims.Email, user.Email)
	}
	if claims.Role != user.Role {
		t.Errorf("ValidateToken() Role = %v, want %v", claims.Role, user.Role)
	}
	if claims.Issuer != Issuer {
		t.Errorf("ValidateToken() Issuer = %v, want %v", claims.Issuer, Issuer)
	}
}

func TestAuthService_ValidateToken_WrongSecret(t *testing.T) {
	service1 := NewAuthService("secret-key-1")
	service2 := NewAuthService("secret-key-2")

	user := &models.User{
		ID:    uuid.New(),
		Email: "test@example.com",
		Role:  "user",
	}

	// Generate with service1
	token, err := service1.GenerateToken(user)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}

	// Validate with service2 (different secret)
	_, err = service2.ValidateToken(token)
	if err != ErrInvalidToken {
		t.Errorf("ValidateToken() with wrong secret should return ErrInvalidToken, got %v", err)
	}
}

func TestAuthService_ValidateToken_InvalidToken(t *testing.T) {
	service := NewAuthService("test-secret")

	tests := []struct {
		name  string
		token string
	}{
		{"empty token", ""},
		{"random string", "not.a.jwt.token"},
		{"malformed JWT", "abc.def"},
		{"invalid base64", "invalid!!!token.here.signature"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.ValidateToken(tt.token)
			if err == nil {
				t.Error("ValidateToken() should return error for invalid token")
			}
		})
	}
}

func TestAuthService_TokenExpiry(t *testing.T) {
	service := NewAuthService("test-secret")

	user := &models.User{
		ID:    uuid.New(),
		Email: "test@example.com",
		Role:  "user",
	}

	token, err := service.GenerateToken(user)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}

	claims, err := service.ValidateToken(token)
	if err != nil {
		t.Fatalf("ValidateToken() error = %v", err)
	}

	// Check expiry is set correctly (24 hours from now)
	expectedExpiry := time.Now().Add(JWTExpiry)
	actualExpiry := claims.ExpiresAt.Time

	// Allow 1 minute tolerance for test execution time
	diff := actualExpiry.Sub(expectedExpiry)
	if diff < -time.Minute || diff > time.Minute {
		t.Errorf("Token expiry is not within expected range, diff = %v", diff)
	}
}

func TestAuthService_ValidateCredentials(t *testing.T) {
	service := NewAuthService("test-secret")

	password := "correctPassword123"
	hash, _ := service.HashPassword(password)

	tests := []struct {
		name     string
		email    string
		password string
		user     *models.User
		wantErr  error
	}{
		{
			name:     "valid credentials",
			email:    "test@example.com",
			password: password,
			user: &models.User{
				Email:        "test@example.com",
				PasswordHash: hash,
			},
			wantErr: nil,
		},
		{
			name:     "wrong password",
			email:    "test@example.com",
			password: "wrongPassword",
			user: &models.User{
				Email:        "test@example.com",
				PasswordHash: hash,
			},
			wantErr: ErrInvalidCredentials,
		},
		{
			name:     "wrong email",
			email:    "wrong@example.com",
			password: password,
			user: &models.User{
				Email:        "test@example.com",
				PasswordHash: hash,
			},
			wantErr: ErrInvalidCredentials,
		},
		{
			name:     "nil user",
			email:    "test@example.com",
			password: password,
			user:     nil,
			wantErr:  ErrInvalidCredentials,
		},
		{
			name:     "oauth user without password",
			email:    "oauth@example.com",
			password: password,
			user: &models.User{
				Email:        "oauth@example.com",
				PasswordHash: "",
			},
			wantErr: ErrInvalidCredentials,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.ValidateCredentials(tt.email, tt.password, tt.user)
			if err != tt.wantErr {
				t.Errorf("ValidateCredentials() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestParseUserID(t *testing.T) {
	validID := "550e8400-e29b-41d4-a716-446655440000"
	invalidID := "not-a-uuid"

	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"valid UUID", validID, false},
		{"invalid UUID", invalidID, true},
		{"empty string", "", true},
		{"partial UUID", "550e8400-e29b-41d4", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseUserID(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseUserID() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestBcryptCost(t *testing.T) {
	// Per SRS Section 3.4, bcrypt cost should be >= 12
	if BcryptCost < 12 {
		t.Errorf("BcryptCost = %d, should be >= 12 per security requirements", BcryptCost)
	}
}

func TestJWTExpiry(t *testing.T) {
	// Per BR-007, session timeout is 24 hours
	if JWTExpiry != 24*time.Hour {
		t.Errorf("JWTExpiry = %v, want 24h", JWTExpiry)
	}
}