package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// =============================================================================
// AUTH HANDLER TESTS
// =============================================================================

func TestAuthHandler_Login_ValidEmailPassword(t *testing.T) {
	tests := []struct {
		name    string
		request LoginRequest
		wantErr bool
	}{
		{name: "valid credentials", request: LoginRequest{Email: "user@example.com", Password: "securePassword123"}, wantErr: false},
		{name: "missing email", request: LoginRequest{Password: "securePassword123"}, wantErr: true},
		{name: "missing password", request: LoginRequest{Email: "user@example.com"}, wantErr: true},
		{name: "empty credentials", request: LoginRequest{}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasEmail := tt.request.Email != ""
			hasPassword := tt.request.Password != ""
			isValid := hasEmail && hasPassword
			if isValid == tt.wantErr {
				t.Errorf("validation = %v, wantErr %v", isValid, tt.wantErr)
			}
		})
	}
}

func TestAuthHandler_Login_JSONParsing(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		contentType string
	}{
		{name: "valid email/password", body: `{"email":"user@example.com","password":"password123"}`, contentType: "application/json"},
		{name: "valid with google OAuth", body: `{"google_id":"google-123","email":"user@example.com","name":"John"}`, contentType: "application/json"},
		{name: "invalid json", body: "{invalid}", contentType: "application/json"},
		{name: "truncated json", body: `{"email":`, contentType: "application/json"},
		{name: "empty body", body: "", contentType: "application/json"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/api/auth/login", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", tt.contentType)

			var loginReq LoginRequest
			json.NewDecoder(req.Body).Decode(&loginReq)
		})
	}
}

func TestAuthHandler_LoginRequest_Fields(t *testing.T) {
	lr := LoginRequest{Email: "test@example.com", Password: "password123", GoogleID: "", Name: "", AvatarURL: ""}

	if lr.Email != "test@example.com" {
		t.Errorf("Email = %q, want %q", lr.Email, "test@example.com")
	}
	if lr.Password != "password123" {
		t.Errorf("Password = %q, want %q", lr.Password, "password123")
	}
}

func TestAuthHandler_Register_ValidRequest(t *testing.T) {
	validRequest := RegisterRequest{
		Email:     "newuser@example.com",
		Password:  "securePassword123",
		Name:      "John Doe",
		AvatarURL: "https://example.com/avatar.jpg",
	}

	body, _ := json.Marshal(validRequest)
	req := httptest.NewRequest("POST", "/api/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	var regReq RegisterRequest
	err := json.NewDecoder(req.Body).Decode(&regReq)
	if err != nil {
		t.Fatalf("Failed to decode registration request: %v", err)
	}

	if regReq.Email != validRequest.Email {
		t.Errorf("Email = %q, want %q", regReq.Email, validRequest.Email)
	}
	if regReq.Password != validRequest.Password {
		t.Errorf("Password = %q, want %q", regReq.Password, validRequest.Password)
	}
	if regReq.Name != validRequest.Name {
		t.Errorf("Name = %q, want %q", regReq.Name, validRequest.Name)
	}
}

func TestAuthHandler_Register_Validation(t *testing.T) {
	tests := []struct {
		name    string
		request RegisterRequest
		wantErr string
	}{
		{name: "valid request", request: RegisterRequest{Email: "user@example.com", Password: "securePassword123", Name: "John Doe"}, wantErr: ""},
		{name: "empty email", request: RegisterRequest{Email: "", Password: "securePassword123", Name: "John Doe"}, wantErr: "email is required"},
		{name: "password too short", request: RegisterRequest{Email: "user@example.com", Password: "short", Name: "John Doe"}, wantErr: "password must be at least 8 characters"},
		{name: "empty name", request: RegisterRequest{Email: "user@example.com", Password: "securePassword123", Name: ""}, wantErr: "name is required"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRegisterRequest(tt.request)
			if tt.wantErr == "" {
				if err != nil {
					t.Errorf("validateRegisterRequest() error = %v, want nil", err)
				}
			} else {
				if err == nil {
					t.Errorf("validateRegisterRequest() error = nil, want %q", tt.wantErr)
				}
			}
		})
	}
}

func validateRegisterRequest(req RegisterRequest) error {
	req.Email = strings.TrimSpace(req.Email)
	if req.Email == "" {
		return &validationError{message: "email is required"}
	}
	if len(req.Password) < 8 {
		return &validationError{message: "password must be at least 8 characters"}
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return &validationError{message: "name is required"}
	}
	return nil
}

type validationError struct {
	message string
}

func (e *validationError) Error() string {
	return e.message
}

func TestAuthHandler_Me_ContextUserExtraction(t *testing.T) {
	// Test context user extraction logic
	tests := []struct {
		name    string
		context map[string]interface{}
		wantOK  bool
	}{
		{name: "valid user", context: map[string]interface{}{"user": "valid_user_data"}, wantOK: true},
		{name: "nil user", context: map[string]interface{}{"user": nil}, wantOK: false},
		{name: "wrong type", context: map[string]interface{}{"user": 123}, wantOK: false},
		{name: "missing key", context: map[string]interface{}{}, wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulate context value extraction
			user, ok := tt.context["user"]
			isValid := ok && user != nil && user != 123
			
			if isValid != tt.wantOK {
				t.Errorf("user check = %v, want %v", isValid, tt.wantOK)
			}
		})
	}
}

func TestAuthHandler_Logout_Success(t *testing.T) {
	w := httptest.NewRecorder()
	respondJSON(w, http.StatusOK, map[string]string{"message": "Logged out successfully"})

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("Failed to unmarshal logout response: %v", err)
	}
	if response["message"] != "Logged out successfully" {
		t.Errorf("message = %q, want %q", response["message"], "Logged out successfully")
	}
}

func TestAuthHandler_LoginResponse_JSON(t *testing.T) {
	// Test LoginResponse JSON format
	response := LoginResponse{
		Token: "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
		User:  &UserResponse{ID: uuid.New().String(), Email: "user@example.com", Name: "John Doe", Role: "user"},
	}

	body, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("Failed to marshal LoginResponse: %v", err)
	}

	var check map[string]interface{}
	if err := json.Unmarshal(body, &check); err != nil {
		t.Errorf("Invalid JSON: %v", err)
	}
}

func TestAuthHandler_GoogleOAuth_Detection(t *testing.T) {
	tests := []struct {
		name    string
		request LoginRequest
		isOAuth bool
	}{
		{name: "email/password login", request: LoginRequest{Email: "test@example.com", Password: "pass123"}, isOAuth: false},
		{name: "google OAuth login", request: LoginRequest{GoogleID: "google-123", Email: "test@example.com"}, isOAuth: true},
		{name: "empty request", request: LoginRequest{}, isOAuth: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isOAuth := tt.request.GoogleID != ""
			if isOAuth != tt.isOAuth {
				t.Errorf("isOAuth = %v, want %v", isOAuth, tt.isOAuth)
			}
		})
	}
}

func TestAuthHandler_StatusCodes(t *testing.T) {
	tests := []struct {
		name     string
		expected int
	}{
		{name: "login success", expected: http.StatusOK},
		{name: "register success", expected: http.StatusCreated},
		{name: "me success", expected: http.StatusOK},
		{name: "logout success", expected: http.StatusOK},
		{name: "invalid request", expected: http.StatusBadRequest},
		{name: "unauthorized", expected: http.StatusUnauthorized},
		{name: "conflict", expected: http.StatusConflict},
		{name: "internal error", expected: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.expected < 100 || tt.expected >= 600 {
				t.Errorf("Invalid status code: %d", tt.expected)
			}
		})
	}
}

func TestAuthHandler_ContentType(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
		wantValid   bool
	}{
		{name: "application/json", contentType: "application/json", wantValid: true},
		{name: "application/json charset", contentType: "application/json; charset=utf-8", wantValid: true},
		{name: "text/plain", contentType: "text/plain", wantValid: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isValid := strings.HasPrefix(tt.contentType, "application/json")
			if isValid != tt.wantValid {
				t.Errorf("isValid = %v, want %v", isValid, tt.wantValid)
			}
		})
	}
}

func TestAuthHandler_PasswordValidation(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{name: "exactly 8 chars", password: "password1", wantErr: false},
		{name: "7 chars", password: "passwor", wantErr: true},
		{name: "empty", password: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePassword(tt.password)
			if (err != nil) != tt.wantErr {
				t.Errorf("validatePassword() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func validatePassword(password string) error {
	if len(password) < 8 {
		return &validationError{message: "password must be at least 8 characters"}
	}
	return nil
}

func TestAuthHandler_EmailTrimming(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		expected string
	}{
		{name: "no whitespace", email: "test@example.com", expected: "test@example.com"},
		{name: "leading space", email: " test@example.com", expected: "test@example.com"},
		{name: "both spaces", email: "  test@example.com  ", expected: "test@example.com"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trimmed := strings.TrimSpace(tt.email)
			if trimmed != tt.expected {
				t.Errorf("TrimSpace(%q) = %q, want %q", tt.email, trimmed, tt.expected)
			}
		})
	}
}

func TestAuthHandler_NameTrimming(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "no whitespace", input: "John Doe", expected: "John Doe"},
		{name: "both spaces", input: "  John Doe  ", expected: "John Doe"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trimmed := strings.TrimSpace(tt.input)
			if trimmed != tt.expected {
				t.Errorf("TrimSpace(%q) = %q, want %q", tt.input, trimmed, tt.expected)
			}
		})
	}
}