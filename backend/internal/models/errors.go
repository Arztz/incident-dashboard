package models

import "errors"

// Common validation errors
var (
	// ErrNotFound indicates a requested resource was not found
	ErrNotFound = errors.New("resource not found")

	// ErrUnauthorized indicates the user is not authenticated
	ErrUnauthorized = errors.New("unauthorized")

	// ErrForbidden indicates the user doesn't have permission
	ErrForbidden = errors.New("forbidden")

	// ErrConflict indicates a resource conflict (e.g., duplicate entry)
	ErrConflict = errors.New("resource conflict")

	// ErrValidation indicates input validation failed
	ErrValidation = errors.New("validation error")

	// ErrInvalidCredentials indicates login credentials are invalid
	ErrInvalidCredentials = errors.New("invalid credentials")

	// ErrTokenExpired indicates the JWT token has expired
	ErrTokenExpired = errors.New("token expired")

	// ErrTokenInvalid indicates the JWT token is malformed or invalid
	ErrTokenInvalid = errors.New("invalid token")
)

// APIError represents a structured error response
type APIError struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details []FieldError      `json:"details,omitempty"`
}

// FieldError represents a field-specific validation error
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ErrorResponse wraps an APIError for JSON responses
type ErrorResponse struct {
	Error APIError `json:"error"`
}

// NewErrorResponse creates a new error response
func NewErrorResponse(code, message string, details ...FieldError) ErrorResponse {
	return ErrorResponse{
		Error: APIError{
			Code:    code,
			Message: message,
			Details: details,
		},
	}
}

// Common error responses
func NewUnauthorizedResponse(message string) ErrorResponse {
	return NewErrorResponse("UNAUTHORIZED", message)
}

func NewNotFoundResponse(message string) ErrorResponse {
	return NewErrorResponse("NOT_FOUND", message)
}

func NewConflictResponse(message string) ErrorResponse {
	return NewErrorResponse("CONFLICT", message)
}

func NewValidationErrorResponse(message string, details ...FieldError) ErrorResponse {
	return NewErrorResponse("VALIDATION_ERROR", message, details...)
}

func NewInternalErrorResponse(message string) ErrorResponse {
	return NewErrorResponse("INTERNAL_ERROR", message)
}