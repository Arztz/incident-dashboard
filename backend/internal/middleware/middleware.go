package middleware

import (
	"github.com/go-chi/chi/v5/middleware"
)

// Re-export chi middleware components for cleaner imports
var (
	Recoverer = middleware.Recoverer
	Logger   = middleware.Logger
	RealIP   = middleware.RealIP
	RequestID = middleware.RequestID
)
