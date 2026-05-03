package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

// EmbeddingConfig configures the embedding service
type EmbeddingConfig struct {
	Provider string // "openai" or "ollama"
	Model    string // "text-embedding-3-small" or "nomic-embed-text"
	APIKey   string
	BaseURL  string // "https://api.openai.com/v1" or "http://localhost:11434"
	Timeout  time.Duration
}

// DefaultEmbeddingConfig returns default configuration from environment
func DefaultEmbeddingConfig() *EmbeddingConfig {
	provider := os.Getenv("EMBEDDING_PROVIDER")
	if provider == "" {
		provider = "openai"
	}

	baseURL := os.Getenv("EMBEDDING_BASE_URL")
	if baseURL == "" {
		if provider == "ollama" {
			baseURL = "http://localhost:11434"
		} else {
			baseURL = "https://api.openai.com/v1"
		}
	}

	model := os.Getenv("EMBEDDING_MODEL")
	if model == "" {
		if provider == "ollama" {
			model = "nomic-embed-text"
		} else {
			model = "text-embedding-3-small"
		}
	}

	return &EmbeddingConfig{
		Provider: provider,
		Model:    model,
		APIKey:   os.Getenv("OPENAI_API_KEY"),
		BaseURL:  baseURL,
		Timeout:  30 * time.Second,
	}
}

// EmbeddingService handles text-to-vector conversion
type EmbeddingService struct {
	config *EmbeddingConfig
	client *http.Client
}

// NewEmbeddingService creates a new embedding service
func NewEmbeddingService(config *EmbeddingConfig) *EmbeddingService {
	return &EmbeddingService{
		config: config,
		client: &http.Client{
			Timeout: config.Timeout,
		},
	}
}

// OpenAIEmbeddingsRequest for OpenAI API
type OpenAIEmbeddingsRequest struct {
	Input []string `json:"input"`
	Model string   `json:"model"`
}

// OpenAIEmbeddingsResponse for OpenAI API
type OpenAIEmbeddingsResponse struct {
	Data []struct {
		Embedding []float32 `json:"embedding"`
	} `json:"data"`
}

// OllamaEmbeddingsRequest for Ollama API
type OllamaEmbeddingsRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
}

// OllamaEmbeddingsResponse for Ollama API
type OllamaEmbeddingsResponse struct {
	Embedding []float32 `json:"embedding"`
}

// EmbeddingResult contains the vector representation
type EmbeddingResult struct {
	Vector    []float32
	Model     string
	Provider  string
	TokenCost int
}

// GenerateEmbedding converts text to vector representation
func (s *EmbeddingService) GenerateEmbedding(ctx context.Context, text string) (*EmbeddingResult, error) {
	if text == "" {
		return nil, fmt.Errorf("text cannot be empty")
	}

	if s.config.Provider == "ollama" {
		return s.generateOllamaEmbedding(ctx, text)
	}
	return s.generateOpenAIEmbedding(ctx, text)
}

// GenerateMultiple creates embeddings for multiple texts
func (s *EmbeddingService) GenerateMultiple(ctx context.Context, texts []string) ([]*EmbeddingResult, error) {
	if len(texts) == 0 {
		return nil, nil
	}

	if s.config.Provider == "ollama" {
		results := make([]*EmbeddingResult, len(texts))
		for i, text := range texts {
			result, err := s.generateOllamaEmbedding(ctx, text)
			if err != nil {
				return nil, fmt.Errorf("failed to embed text %d: %w", i, err)
			}
			results[i] = result
		}
		return results, nil
	}

	return s.generateOpenAIBatch(ctx, texts)
}

func (s *EmbeddingService) generateOpenAIEmbedding(ctx context.Context, text string) (*EmbeddingResult, error) {
	results, err := s.generateOpenAIBatch(ctx, []string{text})
	if err != nil {
		return nil, err
	}
	return results[0], nil
}

func (s *EmbeddingService) generateOpenAIBatch(ctx context.Context, texts []string) ([]*EmbeddingResult, error) {
	reqBody := OpenAIEmbeddingsRequest{
		Input: texts,
		Model: s.config.Model,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", s.config.BaseURL+"/embeddings", bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.config.APIKey)

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call OpenAI API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("OpenAI API returned status %d", resp.StatusCode)
	}

	var result OpenAIEmbeddingsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Approximate token cost (rough estimate: 1 token per 4 chars)
	tokenCost := 0
	for _, text := range texts {
		tokenCost += len(text) / 4
	}

	embeddings := make([]*EmbeddingResult, len(result.Data))
	for i, data := range result.Data {
		embeddings[i] = &EmbeddingResult{
			Vector:    data.Embedding,
			Model:     s.config.Model,
			Provider:  "openai",
			TokenCost: tokenCost / len(texts),
		}
	}

	return embeddings, nil
}

func (s *EmbeddingService) generateOllamaEmbedding(ctx context.Context, text string) (*EmbeddingResult, error) {
	reqBody := OllamaEmbeddingsRequest{
		Model:  s.config.Model,
		Prompt: text,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", s.config.BaseURL+"/api/embeddings", bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call Ollama API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Ollama API returned status %d", resp.StatusCode)
	}

	var result OllamaEmbeddingsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &EmbeddingResult{
		Vector:   result.Embedding,
		Model:    s.config.Model,
		Provider: "ollama",
	}, nil
}

// GetDimensions returns the embedding vector dimensions
func (s *EmbeddingService) GetDimensions() int {
	// OpenAI text-embedding-3-small: 1536 dimensions
	// Ollama nomic-embed-text: 768 dimensions
	if s.config.Provider == "ollama" {
		return 768
	}
	return 1536
}

// HealthCheck verifies embedding service is accessible
func (s *EmbeddingService) HealthCheck(ctx context.Context) error {
	if s.config.Provider == "ollama" {
		req, err := http.NewRequestWithContext(ctx, "GET", s.config.BaseURL+"/api/tags", nil)
		if err != nil {
			return err
		}
		resp, err := s.client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("Ollama not healthy: status %d", resp.StatusCode)
		}
		return nil
	}
	// OpenAI doesn't have a simple health endpoint
	// Just verify we have an API key
	if s.config.APIKey == "" {
		return fmt.Errorf("OpenAI API key not configured")
	}
	return nil
}