package config

import (
	"os"
	"strconv"
)

// Package config handles application configuration loading from environment variables.

// Config holds all application configuration values loaded from environment variables.
type Config struct {
	Port              string
	Host              string
	DatabaseURL       string
	DatabaseMaxConns  int
	QdrantURL         string
	QdrantCollection  string
	CORSOrigin        string
	SessionSecret     string
	JWTKey            string
	EmbeddingProvider string
	OpenAIAPIKey      string
	OllamaURL         string
	LogLevel          string
}

// New creates a new Config instance with default values.
func New() *Config {
	return &Config{
		Port:              "8080",
		Host:              "0.0.0.0",
		DatabaseMaxConns:  25,
		QdrantURL:         "http://localhost:6333",
		QdrantCollection:  "incidents",
		CORSOrigin:        "http://localhost:3000",
		EmbeddingProvider: "openai",
		OllamaURL:         "http://localhost:11434",
		LogLevel:          "debug",
	}
}

// LoadFromEnv loads configuration from environment variables.
func LoadFromEnv() *Config {
	cfg := New()

	if port := os.Getenv("PORT"); port != "" {
		cfg.Port = port
	}
	if host := os.Getenv("HOST"); host != "" {
		cfg.Host = host
	}
	if dbURL := os.Getenv("DATABASE_URL"); dbURL != "" {
		cfg.DatabaseURL = dbURL
	}
	if maxConns := os.Getenv("DATABASE_MAX_CONNECTIONS"); maxConns != "" {
		if val, err := strconv.Atoi(maxConns); err == nil && val > 0 {
			cfg.DatabaseMaxConns = val
		}
	}
	if qdrantURL := os.Getenv("QDRANT_URL"); qdrantURL != "" {
		cfg.QdrantURL = qdrantURL
	}
	if qdrantColl := os.Getenv("QDRANT_COLLECTION"); qdrantColl != "" {
		cfg.QdrantCollection = qdrantColl
	}
	if cors := os.Getenv("CORS_ORIGIN"); cors != "" {
		cfg.CORSOrigin = cors
	}
	if secret := os.Getenv("SESSION_SECRET"); secret != "" {
		cfg.SessionSecret = secret
	}
	if jwtKey := os.Getenv("JWT_SECRET"); jwtKey != "" {
		cfg.JWTKey = jwtKey
	}
	if provider := os.Getenv("EMBEDDING_PROVIDER"); provider != "" {
		cfg.EmbeddingProvider = provider
	}
	if openaiKey := os.Getenv("OPENAI_API_KEY"); openaiKey != "" {
		cfg.OpenAIAPIKey = openaiKey
	}
	if ollamaURL := os.Getenv("OLLAMA_URL"); ollamaURL != "" {
		cfg.OllamaURL = ollamaURL
	}
	if logLevel := os.Getenv("LOG_LEVEL"); logLevel != "" {
		cfg.LogLevel = logLevel
	}

	return cfg
}