package services

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestEmbeddingServiceOpenAI(t *testing.T) {
	// Skip if no API key
	if os.Getenv("OPENAI_API_KEY") == "" {
		t.Skip("Skipping OpenAI test - no API key")
	}

	config := &EmbeddingConfig{
		Provider: "openai",
		Model:    "text-embedding-3-small",
		APIKey:   os.Getenv("OPENAI_API_KEY"),
		BaseURL:  "https://api.openai.com/v1",
	}

	service := NewEmbeddingService(config)

	ctx := context.Background()
	result, err := service.GenerateEmbedding(ctx, "Hello, world!")
	if err != nil {
		t.Fatalf("Failed to generate embedding: %v", err)
	}

	if len(result.Vector) != 1536 {
		t.Errorf("Expected 1536 dimensions, got %d", len(result.Vector))
	}

	if result.Provider != "openai" {
		t.Errorf("Expected provider 'openai', got '%s'", result.Provider)
	}
}

func TestEmbeddingServiceOllama(t *testing.T) {
	// Skip if Ollama not running or not properly configured
	config := &EmbeddingConfig{
		Provider: "ollama",
		Model:    "nomic-embed-text",
		BaseURL:  "http://localhost:11434",
	}

	service := NewEmbeddingService(config)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := service.HealthCheck(ctx)
	if err != nil {
		t.Skip("Skipping Ollama test - not running or not properly configured")
	}

	result, err := service.GenerateEmbedding(ctx, "Hello, world!")
	if err != nil {
		t.Skipf("Skipping Ollama test - embedding generation failed: %v", err)
	}

	if len(result.Vector) != 768 {
		t.Errorf("Expected 768 dimensions, got %d", len(result.Vector))
	}

	if result.Provider != "ollama" {
		t.Errorf("Expected provider 'ollama', got '%s'", result.Provider)
	}
}

func TestDefaultEmbeddingConfig(t *testing.T) {
	// Test default provider fallback
	os.Unsetenv("EMBEDDING_PROVIDER")
	os.Unsetenv("EMBEDDING_BASE_URL")
	os.Unsetenv("EMBEDDING_MODEL")

	config := DefaultEmbeddingConfig()

	if config.Provider != "openai" {
		t.Errorf("Expected default provider 'openai', got '%s'", config.Provider)
	}
	if config.BaseURL != "https://api.openai.com/v1" {
		t.Errorf("Expected default baseURL 'https://api.openai.com/v1', got '%s'", config.BaseURL)
	}
	if config.Model != "text-embedding-3-small" {
		t.Errorf("Expected default model 'text-embedding-3-small', got '%s'", config.Model)
	}
	if config.Timeout != 30*1e9 { // 30 seconds in nanoseconds
		t.Errorf("Expected timeout 30s, got %v", config.Timeout)
	}
}

func TestDefaultEmbeddingConfigOllama(t *testing.T) {
	os.Setenv("EMBEDDING_PROVIDER", "ollama")
	defer os.Unsetenv("EMBEDDING_PROVIDER")

	config := DefaultEmbeddingConfig()

	if config.Provider != "ollama" {
		t.Errorf("Expected provider 'ollama', got '%s'", config.Provider)
	}
	if config.BaseURL != "http://localhost:11434" {
		t.Errorf("Expected baseURL 'http://localhost:11434', got '%s'", config.BaseURL)
	}
	if config.Model != "nomic-embed-text" {
		t.Errorf("Expected model 'nomic-embed-text', got '%s'", config.Model)
	}
}

func TestGenerateEmbeddingEmptyText(t *testing.T) {
	config := &EmbeddingConfig{Provider: "openai"}
	service := NewEmbeddingService(config)

	ctx := context.Background()
	_, err := service.GenerateEmbedding(ctx, "")
	if err == nil {
		t.Error("Expected error for empty text, got nil")
	}
}

func TestGenerateMultipleEmpty(t *testing.T) {
	config := &EmbeddingConfig{Provider: "openai"}
	service := NewEmbeddingService(config)

	ctx := context.Background()
	result, err := service.GenerateMultiple(ctx, []string{})
	if err != nil {
		t.Errorf("Expected no error for empty texts, got: %v", err)
	}
	if result != nil {
		t.Errorf("Expected nil result for empty texts, got: %v", result)
	}
}

func TestGetDimensions(t *testing.T) {
	tests := []struct {
		provider string
		expected int
	}{
		{"openai", 1536},
		{"ollama", 768},
	}

	for _, tc := range tests {
		config := &EmbeddingConfig{Provider: tc.provider}
		service := NewEmbeddingService(config)
		dimensions := service.GetDimensions()
		if dimensions != tc.expected {
			t.Errorf("Provider %s: expected %d dimensions, got %d", tc.provider, tc.expected, dimensions)
		}
	}
}

func TestHealthCheckOllamaNotRunning(t *testing.T) {
	config := &EmbeddingConfig{
		Provider: "ollama",
		BaseURL:  "http://localhost:19999", // Non-existent port
		Timeout:  100 * time.Millisecond,
	}
	service := NewEmbeddingService(config)

	ctx := context.Background()
	err := service.HealthCheck(ctx)
	if err == nil {
		t.Error("Expected error when Ollama is not running")
	}
}

func TestHealthCheckOpenAIMissingKey(t *testing.T) {
	originalKey := os.Getenv("OPENAI_API_KEY")
	os.Unsetenv("OPENAI_API_KEY")
	defer func() {
		if originalKey != "" {
			os.Setenv("OPENAI_API_KEY", originalKey)
		}
	}()

	config := &EmbeddingConfig{
		Provider: "openai",
		APIKey:   "",
	}
	service := NewEmbeddingService(config)

	ctx := context.Background()
	err := service.HealthCheck(ctx)
	if err == nil {
		t.Error("Expected error when OpenAI API key is missing")
	}
}