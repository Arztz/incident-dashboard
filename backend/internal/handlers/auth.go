package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"incident-dashboard/internal/models"
	"incident-dashboard/internal/repositories"
	"incident-dashboard/internal/services"
)

// AuthHandler handles authentication endpoints
type AuthHandler struct {
	authService *services.AuthService
	userRepo    *repositories.UserRepository
}

// NewAuthHandler creates a new AuthHandler
func NewAuthHandler(authService *services.AuthService, userRepo *repositories.UserRepository) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		userRepo:    userRepo,
	}
}

// Login godoc
// @Summary Login
// @Description Authenticate user with email/password or Google OAuth
// @Tags auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login credentials"
// @Success 200 {object} LoginResponse "Login successful"
// @Failure 400 {object} map[string]string "Invalid request body"
// @Failure 401 {object} map[string]string "Invalid credentials"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/auth/login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	var user *models.User
	var err error

	// Handle Google OAuth login
	if req.GoogleID != "" {
		user, err = h.userRepo.CreateWithGoogle(req.GoogleID, req.Email, req.Name, req.AvatarURL)
	} else {
		// Handle email/password login
		if req.Email == "" || req.Password == "" {
			respondError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Email and password are required")
			return
		}

		user, err = h.userRepo.FindByEmail(req.Email)
		if err != nil {
			if errors.Is(err, models.ErrNotFound) {
				respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid email or password")
				return
			}
			respondError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to authenticate")
			return
		}

		// Verify password using auth service method
		if !h.authService.CheckPassword(req.Password, user.PasswordHash) {
			respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid email or password")
			return
		}
	}

	// Generate JWT token (service method takes *models.User)
	token, err := h.authService.GenerateToken(user)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to generate token")
		return
	}

	// Update last login (non-blocking)
	go func() {
		_ = h.userRepo.UpdateLastLogin(user.ID)
	}()

	respondJSON(w, http.StatusOK, LoginResponse{
		Token: token,
		User:  ToUserResponse(user),
	})
}

// Me godoc
// @Summary Get current user
// @Description Returns the currently authenticated user
// @Tags auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} UserResponse "User profile"
// @Failure 401 {object} map[string]string "Not authenticated"
// @Router /api/auth/me [get]
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value("user").(*models.User)
	if !ok || user == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Not authenticated")
		return
	}

	respondJSON(w, http.StatusOK, ToUserResponse(user))
}

// Logout godoc
// @Summary Logout
// @Description Invalidate the current session
// @Tags auth
// @Produce json
// @Success 200 {object} map[string]string "Logout successful"
// @Router /api/auth/logout [post]
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// Client should delete the token from storage
	// Server-side token invalidation can be added with a token blacklist if needed
	respondJSON(w, http.StatusOK, map[string]string{
		"message": "Logged out successfully",
	})
}

// Register godoc
// @Summary Register
// @Description Create a new user account
// @Tags auth
// @Accept json
// @Produce json
// @Param request body RegisterRequest true "Registration data"
// @Success 201 {object} LoginResponse "User created successfully"
// @Failure 400 {object} map[string]string "Validation error"
// @Failure 409 {object} map[string]string "Email already registered"
// @Router /api/auth/register [post]
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	// Validate email
	req.Email = strings.TrimSpace(req.Email)
	if req.Email == "" {
		respondError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Email is required")
		return
	}

	// Validate password strength (minimum 8 characters per SRS)
	if len(req.Password) < 8 {
		respondError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Password must be at least 8 characters")
		return
	}

	// Validate name
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		respondError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Name is required")
		return
	}

	// Hash password using auth service
	hashedPassword, err := h.authService.HashPassword(req.Password)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to process password")
		return
	}

	// Create user
	createReq := &models.UserCreateRequest{
		Email:      req.Email,
		Name:       req.Name,
		Password:   hashedPassword,
		AvatarURL:  req.AvatarURL,
	}

	user, err := h.userRepo.Create(createReq)
	if err != nil {
		if errors.Is(err, models.ErrConflict) {
			respondError(w, http.StatusConflict, "CONFLICT", "Email already registered")
			return
		}
		respondError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create user")
		return
	}

	// Generate JWT token
	token, err := h.authService.GenerateToken(user)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to generate token")
		return
	}

	respondJSON(w, http.StatusCreated, LoginResponse{
		Token: token,
		User:  ToUserResponse(user),
	})
}

// LoginRequest represents the login request body
// @Description Login credentials for email/password or Google OAuth
type LoginRequest struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	GoogleID  string `json:"google_id"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
}

// RegisterRequest represents the registration request body
// @Description Registration data for creating a new user account
type RegisterRequest struct {
	Email     string `json:"email" example:"user@example.com"`
	Password  string `json:"password" example:"securepassword123"`
	Name      string `json:"name" example:"John Doe"`
	AvatarURL string `json:"avatar_url,omitempty" example:"https://example.com/avatar.jpg"`
}

// LoginResponse represents the login response
// @Description Response containing JWT token and user profile
type LoginResponse struct {
	Token string        `json:"token"`
	User  *UserResponse `json:"user"`
}

// UserResponse represents the user response format
// @Description User profile information
type UserResponse struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	Role      string `json:"role"`
	AvatarURL string `json:"avatar_url,omitempty"`
}

// ToUserResponse converts a User to a response-friendly format
func ToUserResponse(u *models.User) *UserResponse {
	return &UserResponse{
		ID:        u.ID.String(),
		Email:     u.Email,
		Name:      u.Name,
		Role:      u.Role,
		AvatarURL: u.AvatarURL,
	}
}

// respondJSON writes a JSON response
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// respondError writes an error response
func respondError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"code": code, "message": message})
}