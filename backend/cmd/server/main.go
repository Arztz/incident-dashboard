package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	_ "embed"
	"incident-dashboard/docs"
	"incident-dashboard/internal/handlers"
	appmiddleware "incident-dashboard/internal/middleware"
	"incident-dashboard/internal/repositories"
	"incident-dashboard/internal/services"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

// EmbeddingProviderAdapter wraps services.EmbeddingService to implement repositories.EmbeddingProvider
type EmbeddingProviderAdapter struct {
	delegate *services.EmbeddingService
}

// NewEmbeddingProviderAdapter creates a new adapter
func NewEmbeddingProviderAdapter(svc *services.EmbeddingService) *EmbeddingProviderAdapter {
	return &EmbeddingProviderAdapter{delegate: svc}
}

// GenerateEmbedding converts text to vector representation
func (a *EmbeddingProviderAdapter) GenerateEmbedding(ctx context.Context, text string) (*repositories.EmbeddingResult, error) {
	result, err := a.delegate.GenerateEmbedding(ctx, text)
	if err != nil {
		return nil, err
	}
	return &repositories.EmbeddingResult{
		Vector:    result.Vector,
		Model:     result.Model,
		Provider:  result.Provider,
		TokenCost: result.TokenCost,
	}, nil
}

// GenerateMultiple converts multiple texts to vectors
func (a *EmbeddingProviderAdapter) GenerateMultiple(ctx context.Context, texts []string) ([]*repositories.EmbeddingResult, error) {
	results, err := a.delegate.GenerateMultiple(ctx, texts)
	if err != nil {
		return nil, err
	}
	adapted := make([]*repositories.EmbeddingResult, len(results))
	for i, r := range results {
		if r != nil {
			adapted[i] = &repositories.EmbeddingResult{
				Vector:    r.Vector,
				Model:     r.Model,
				Provider:  r.Provider,
				TokenCost: r.TokenCost,
			}
		}
	}
	return adapted, nil
}

// GetDimensions returns the embedding vector dimensions
func (a *EmbeddingProviderAdapter) GetDimensions() int {
	return a.delegate.GetDimensions()
}

// HealthCheck checks if the embedding service is available
func (a *EmbeddingProviderAdapter) HealthCheck(ctx context.Context) error {
	return a.delegate.HealthCheck(ctx)
}

// @title Incident Dashboard API
// @version 1.0
// @description Backend API server for the Incident Dashboard application
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

func main() {
	// Load environment variables from .env file (if present)
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Database connection
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/incident_dashboard?sslmode=disable"
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Verify database connection
	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
	log.Println("Connected to database")

	// Initialize repositories
	userRepo := repositories.NewUserRepository(db)
	incidentRepo := repositories.NewIncidentRepository(db)
	skillRepo := repositories.NewSkillRepository(db)
	searchRepo := repositories.NewSearchRepository(db)

	// Initialize schema
	if err := userRepo.InitSchema(); err != nil {
		log.Fatalf("Failed to initialize database schema: %v", err)
	}
	if err := incidentRepo.InitSchema(); err != nil {
		log.Fatalf("Failed to initialize incident schema: %v", err)
	}
	if err := skillRepo.InitSchema(); err != nil {
		log.Fatalf("Failed to initialize skill schema: %v", err)
	}

	// Initialize services
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "your-256-bit-secret-change-in-production"
		log.Println("WARNING: Using default JWT secret. Set JWT_SECRET environment variable.")
	}
	authService := services.NewAuthService(jwtSecret)
	incidentService := services.NewIncidentService(incidentRepo)
	embeddingConfig := services.DefaultEmbeddingConfig()
	embeddingService := services.NewEmbeddingService(embeddingConfig)
	skillService := services.NewSkillService(skillRepo, incidentRepo, embeddingService)

	// Initialize semantic search repository (may be nil if Qdrant not available)
	var semanticRepo *repositories.SemanticSearchRepository
	qdrantConfig := repositories.DefaultQdrantConfig()
	qdrantClient, err := repositories.NewQdrantClient(qdrantConfig)
	if err != nil {
		log.Printf("Warning: Qdrant not available, semantic search disabled: %v", err)
	} else {
		embeddingAdapter := NewEmbeddingProviderAdapter(embeddingService)
		semanticRepo = repositories.NewSemanticSearchRepository(qdrantClient, embeddingAdapter)
		// Ensure collections exist
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		if err := semanticRepo.EnsureCollections(ctx); err != nil {
			log.Printf("Warning: Failed to ensure Qdrant collections: %v", err)
		}
		cancel()
	}

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService, userRepo)
	incidentHandler := handlers.NewIncidentHandler(incidentService)
	skillHandler := handlers.NewSkillHandler(skillService)
	searchHandler := handlers.NewSearchHandler(searchRepo, semanticRepo, incidentRepo)

	// Initialize chi router
	r := chi.NewRouter()

	// Setup middleware
	setupMiddleware(r)

	// Setup routes
	setupRoutes(r, authHandler, incidentHandler, skillHandler, searchHandler, authService, userRepo)

	// Get server configuration
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	host := os.Getenv("HOST")
	if host == "" {
		host = "0.0.0.0"
	}

	addr := host + ":" + port

	log.Printf("Starting server on %s", addr)
	log.Printf("Health check available at http://%s/health", addr)

	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// setupMiddleware configures all middleware for the router
func setupMiddleware(r *chi.Mux) {
	// Recoverer middleware - handles panics gracefully
	r.Use(chiMiddleware.Recoverer)

	// Custom AppLogger middleware - logs HTTP requests with duration
	r.Use(appmiddleware.AppLogger)

	// Request ID middleware - adds unique ID to each request
	r.Use(chiMiddleware.RequestID)

	// Real IP middleware - extracts real client IP
	r.Use(chiMiddleware.RealIP)

	// CORS middleware - handles cross-origin requests
	r.Use(cors.Handler(cors.Options{
		// Allowed origins
		AllowedOrigins: []string{
			os.Getenv("CORS_ORIGIN"), // e.g., http://localhost:3000
			"http://localhost:3000",
			"http://localhost:3001",
		},
		// Allowed methods
		AllowedMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodPatch,
			http.MethodDelete,
			http.MethodOptions,
		},
		// Allowed headers
		AllowedHeaders: []string{
			"Accept",
			"Authorization",
			"Content-Type",
			"X-CSRF-Token",
			"X-Request-ID",
		},
		// Expose headers
		ExposedHeaders: []string{
			"X-Request-ID",
		},
		// Allow credentials
		AllowCredentials: true,
		// Max age (preflight cache duration)
		MaxAge: 300,
	}))
}

// setupRoutes configures all API routes
func setupRoutes(
	r *chi.Mux,
	authHandler *handlers.AuthHandler,
	incidentHandler *handlers.IncidentHandler,
	skillHandler *handlers.SkillHandler,
	searchHandler *handlers.SearchHandler,
	authService *services.AuthService,
	userRepo *repositories.UserRepository,
) {
	// Health check endpoint - no auth required
	r.Get("/health", healthCheckHandler)

	// Swagger documentation endpoint - serve swagger.yaml
	r.HandleFunc("/api/docs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-yaml")
		data, _ := docs.SwaggerYAML()
		if data == nil {
			// Fallback to JSON if YAML generation fails
			w.Header().Set("Content-Type", "application/json")
			data, _ = docs.SwaggerJSON()
		}
		if data != nil {
			w.Write(data)
		}
	})

	// Swagger UI
	r.HandleFunc("/api/docs/ui", func(w http.ResponseWriter, r *http.Request) {
		html := `<!DOCTYPE html>
<html>
<head>
    <title>Incident Dashboard API Docs</title>
    <link rel="stylesheet" type="text/css" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
    <script>
        window.onload = function() {
            SwaggerUIBundle({
                url: "/api/docs",
                dom_id: '#swagger-ui',
                presets: [
                    SwaggerUIBundle.presets.apis,
                    SwaggerUIBundle.SwaggerUIStandalonePreset
                ],
                layout: "StandaloneLayout"
            });
        };
    </script>
</body>
</html>`
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(html))
	})

	// Redirect root docs path to UI
	r.Get("/api/docs/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/api/docs/ui", http.StatusMovedPermanently)
	})

	// Auth middleware for protected routes
	authMw := appmiddleware.NewAuthMiddleware(authService, userRepo)

	// API routes group
	r.Route("/api", func(r chi.Router) {
		// Auth routes (public)
		r.Route("/auth", func(r chi.Router) {
			r.Post("/login", authHandler.Login)
			r.Post("/register", authHandler.Register)
			r.Post("/logout", authHandler.Logout)

			// Protected auth routes - require authentication
			r.Group(func(r chi.Router) {
				r.Use(authMw.RequireAuth)
				r.Get("/me", authHandler.Me)
			})
		})

		// Search routes (protected)
		r.Route("/search", func(r chi.Router) {
			r.Use(authMw.RequireAuth)
			r.Get("/", searchHandler.UnifiedSearch)
			r.Get("/related/{id}", searchHandler.RelatedIncidents)
			r.Get("/suggestions", searchHandler.GetSuggestions)
			r.Get("/stats", searchHandler.GetSearchStats)
		})

		// Incidents routes (protected)
		r.Route("/incidents", func(r chi.Router) {
			r.Use(authMw.RequireAuth)
			r.Get("/", incidentHandler.List)
			r.Post("/", incidentHandler.Create)
			r.Get("/{id}", incidentHandler.Get)
			r.Put("/{id}", incidentHandler.Update)
			r.Delete("/{id}", incidentHandler.Delete)

			// Skill links
			r.Post("/{id}/skills", incidentHandler.LinkSkill)
			r.Delete("/{id}/skills/{skillID}", incidentHandler.UnlinkSkill)
		})

		// Skills routes (protected)
		r.Route("/skills", func(r chi.Router) {
			r.Use(authMw.RequireAuth)
			r.Get("/", skillHandler.List)
			r.Post("/", skillHandler.Create)
			r.Get("/{id}", skillHandler.Get)
			r.Put("/{id}", skillHandler.Update)
			r.Delete("/{id}", skillHandler.Delete)
			r.Get("/{id}/incidents", skillHandler.GetIncidents)
			r.Post("/from-incident/{id}", skillHandler.CreateFromIncident)
		})
	})
}

// healthCheckHandler returns the health status of the API
// @Summary Health check
// @Description Returns the health status of the API server
// @Tags health
// @Produce json
// @Success 200 {object} HealthResponse
// @Router /health [get]
func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	response := HealthResponse{
		Status:  "healthy",
		Version: "1.0.0",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(response)
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}
