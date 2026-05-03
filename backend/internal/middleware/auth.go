package middleware

import (
	"context"
	"log"
	"net/http"
	"strings"

	"incident-dashboard/internal/models"
	"incident-dashboard/internal/repositories"
	"incident-dashboard/internal/services"

	"github.com/google/uuid"
)

// ContextKey is a type for context keys to prevent collisions
type ContextKey string

const (
	// UserContextKey is the key used to store user in context
	// NOTE: Handlers expect a string key "user", so we use that directly
	UserContextKey ContextKey = "user"
)

// AuthMiddleware handles JWT authentication for protected routes
type AuthMiddleware struct {
	authService *services.AuthService
	userRepo    *repositories.UserRepository
}

// NewAuthMiddleware creates a new AuthMiddleware instance
func NewAuthMiddleware(authService *services.AuthService, userRepo *repositories.UserRepository) *AuthMiddleware {
	return &AuthMiddleware{
		authService: authService,
		userRepo:    userRepo,
	}
}

// RequireAuth validates JWT token and adds user to context
// Returns 401 if token is missing, invalid, or user not found
func (m *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract Authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			log.Printf("AUTH_DEBUG: Missing authorization header")
			http.Error(w, "Missing authorization header", http.StatusUnauthorized)
			return
		}

		// Expect "Bearer <token>" format
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			log.Printf("AUTH_DEBUG: Invalid authorization format: %s", authHeader[:min(50, len(authHeader))])
			http.Error(w, "Invalid authorization format", http.StatusUnauthorized)
			return
		}

		tokenString := strings.TrimSpace(parts[1])
		if tokenString == "" {
			log.Printf("AUTH_DEBUG: Missing token")
			http.Error(w, "Missing token", http.StatusUnauthorized)
			return
		}

		// Validate token
		log.Printf("AUTH_DEBUG: Validating token...")
		claims, err := m.authService.ValidateToken(tokenString)
		if err != nil {
			log.Printf("AUTH_DEBUG: Token validation failed: %v", err)
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}
		log.Printf("AUTH_DEBUG: Token validated for user %s", claims.UserID)

		// Parse user ID from claims
		userID, err := uuid.Parse(claims.UserID)
		if err != nil {
			log.Printf("AUTH_DEBUG: Invalid user ID in claims: %s", claims.UserID)
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		// Get user from database to ensure they still exist and get fresh data
		log.Printf("AUTH_DEBUG: Looking up user ID: %s", userID)
		user, err := m.userRepo.FindByID(userID)
		log.Printf("AUTH_DEBUG: FindByID returned user=%v, err=%v", user, err)
		if err != nil || user == nil {
			log.Printf("AUTH_DEBUG: User not found in database")
			http.Error(w, "User not found", http.StatusUnauthorized)
			return
		}

		// Add user to context using "user" key so handlers can retrieve it
		// Context keys must match exactly - handlers use string literal "user"
		ctx := context.WithValue(r.Context(), "user", user)
		log.Printf("AUTH_DEBUG: User added to context")
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// OptionalAuth adds user to context if token is present but doesn't require it
// Allows both authenticated and anonymous requests to pass through
func (m *AuthMiddleware) OptionalAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			// No auth header, continue without user in context
			next.ServeHTTP(w, r)
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			// Invalid format, continue without user in context
			next.ServeHTTP(w, r)
			return
		}

		tokenString := strings.TrimSpace(parts[1])
		if tokenString == "" {
			next.ServeHTTP(w, r)
			return
		}

		// Try to validate token - don't fail if invalid
		claims, err := m.authService.ValidateToken(tokenString)
		if err == nil {
			userID, err := uuid.Parse(claims.UserID)
			if err == nil {
				if user, err := m.userRepo.FindByID(userID); err == nil && user != nil {
					ctx := context.WithValue(r.Context(), "user", user)
					r = r.WithContext(ctx)
				}
			}
		}

		next.ServeHTTP(w, r)
	})
}

// RequireRole creates middleware that checks if the authenticated user has the required role
// Must be used after RequireAuth middleware
func RequireRole(role string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := r.Context().Value("user").(*models.User)
			if !ok || user == nil {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			if user.Role != role {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RequireAdmin is a convenience function for admin-only routes
func RequireAdmin(next http.Handler) http.Handler {
	return RequireRole("admin")(next)
}

// GetUserFromContext retrieves the authenticated user from the request context
// Returns nil if user is not authenticated
func GetUserFromContext(r *http.Request) *models.User {
	user, ok := r.Context().Value("user").(*models.User)
	if !ok {
		return nil
	}
	return user
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
