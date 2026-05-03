package repositories

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/qdrant/go-client/qdrant"
)

// Collection constants
const (
	// IncidentCollection is the collection for incident embeddings
	IncidentCollection = "incidents"
	// SkillCollection is the collection for skill embeddings
	SkillCollection = "skills"
)

// QdrantConfig holds Qdrant connection settings
type QdrantConfig struct {
	Host       string
	Port       int
	APIKey     string
	UseTLS     bool
	Timeout    time.Duration
	Dimensions int
}

// DefaultQdrantConfig returns config from environment variables
func DefaultQdrantConfig() *QdrantConfig {
	dimensions := 1536 // default for OpenAI text-embedding-3-small
	if os.Getenv("EMBEDDING_PROVIDER") == "ollama" {
		dimensions = 768 // nomic-embed-text dimension
	}

	port := 6334
	if p := os.Getenv("QDRANT_GRPC_PORT"); p != "" {
		fmt.Sscanf(p, "%d", &port)
	}

	return &QdrantConfig{
		Host:       getEnv("QDRANT_HOST", "localhost"),
		Port:       port,
		APIKey:     getEnv("QDRANT_API_KEY", ""),
		UseTLS:     os.Getenv("QDRANT_USE_TLS") == "true",
		Timeout:    30 * time.Second,
		Dimensions: dimensions,
	}
}

// QdrantClient wraps the Qdrant client
type QdrantClient struct {
	client    *qdrant.Client
	config    *QdrantConfig
	connected bool
}

// NewQdrantClient creates a new Qdrant client
func NewQdrantClient(config *QdrantConfig) (*QdrantClient, error) {
	client, err := qdrant.NewClient(&qdrant.Config{
		Host:   config.Host,
		Port:   config.Port,
		APIKey: config.APIKey,
		UseTLS: config.UseTLS,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Qdrant client: %w", err)
	}

	qc := &QdrantClient{
		client: client,
		config: config,
	}

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), config.Timeout)
	defer cancel()

	if err := qc.Ping(ctx); err != nil {
		return nil, fmt.Errorf("Qdrant connection failed: %w", err)
	}

	qc.connected = true
	return qc, nil
}

// IsConnected returns whether the client is connected to Qdrant
func (qc *QdrantClient) IsConnected() bool {
	return qc.connected
}

// Ping checks if Qdrant is accessible
func (qc *QdrantClient) Ping(ctx context.Context) error {
	_, err := qc.client.HealthCheck(ctx)
	return err
}

// EnsureCollection creates a collection if it doesn't exist
func (qc *QdrantClient) EnsureCollection(ctx context.Context, name string) error {
	// Check if collection exists
	exists, err := qc.client.CollectionExists(ctx, name)
	if err != nil {
		return fmt.Errorf("failed to check collection: %w", err)
	}

	if exists {
		return nil
	}

	// Create collection with vector config
	err = qc.client.CreateCollection(ctx, &qdrant.CreateCollection{
		CollectionName: name,
		VectorsConfig: qdrant.NewVectorsConfig(&qdrant.VectorParams{
			Size:     uint64(qc.config.Dimensions),
			Distance: qdrant.Distance_Cosine,
		}),
	})
	if err != nil {
		return fmt.Errorf("failed to create collection %s: %w", name, err)
	}

	return nil
}

// UpsertPoint adds or updates a vector point
func (qc *QdrantClient) UpsertPoint(ctx context.Context, collection string, id string, vector []float32, payload map[string]interface{}) error {
	point := &qdrant.PointStruct{
		Id:      qdrant.NewID(id),
		Vectors: qdrant.NewVectorsDense(vector),
		Payload: qdrant.NewValueMap(payload),
	}

	_, err := qc.client.Upsert(ctx, &qdrant.UpsertPoints{
		CollectionName: collection,
		Points:         []*qdrant.PointStruct{point},
	})

	return err
}

// UpsertPoints adds or updates multiple vector points
func (qc *QdrantClient) UpsertPoints(ctx context.Context, collection string, points []*qdrant.PointStruct) error {
	_, err := qc.client.Upsert(ctx, &qdrant.UpsertPoints{
		CollectionName: collection,
		Points:         points,
	})
	return err
}

// Search performs a semantic search using the Points client directly
func (qc *QdrantClient) Search(ctx context.Context, collection string, queryVector []float32, limit int, filters *qdrant.Filter) ([]QdrantSearchResult, error) {
	searchReq := &qdrant.SearchPoints{
		CollectionName: collection,
		Vector:         queryVector,
		Limit:          uint64(limit),
		WithPayload:    qdrant.NewWithPayload(true),
	}

	if filters != nil {
		searchReq.Filter = filters
	}

	// Use the Points client directly for Search
	results, err := qc.client.GetPointsClient().Search(ctx, searchReq)
	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}

	searchResults := make([]QdrantSearchResult, len(results.GetResult()))
	for i, result := range results.GetResult() {
		payload := result.Payload
		payloadMap := make(map[string]interface{})

		for key, val := range payload {
			payloadMap[key] = qdrantValueToGo(val)
		}

		searchResults[i] = QdrantSearchResult{
			ID:      result.Id.GetUuid(),
			Score:   float64(result.Score),
			Payload: payloadMap,
		}
	}

	return searchResults, nil
}

// SearchWithScoreThreshold performs a semantic search with a minimum score threshold
func (qc *QdrantClient) SearchWithScoreThreshold(ctx context.Context, collection string, queryVector []float32, limit int, minScore float32, filters *qdrant.Filter) ([]QdrantSearchResult, error) {
	minScorePtr := minScore
	searchReq := &qdrant.SearchPoints{
		CollectionName: collection,
		Vector:         queryVector,
		Limit:          uint64(limit),
		ScoreThreshold: &minScorePtr,
		WithPayload:    qdrant.NewWithPayload(true),
	}

	if filters != nil {
		searchReq.Filter = filters
	}

	results, err := qc.client.GetPointsClient().Search(ctx, searchReq)
	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}

	searchResults := make([]QdrantSearchResult, 0, len(results.GetResult()))
	for _, result := range results.GetResult() {
		payload := result.Payload
		payloadMap := make(map[string]interface{})

		for key, val := range payload {
			payloadMap[key] = qdrantValueToGo(val)
		}

		searchResults = append(searchResults, QdrantSearchResult{
			ID:      result.Id.GetUuid(),
			Score:   float64(result.Score),
			Payload: payloadMap,
		})
	}

	return searchResults, nil
}

// DeletePoint removes a vector point
func (qc *QdrantClient) DeletePoint(ctx context.Context, collection string, id string) error {
	_, err := qc.client.Delete(ctx, &qdrant.DeletePoints{
		CollectionName: collection,
		Points:         qdrant.NewPointsSelectorIDs([]*qdrant.PointId{qdrant.NewID(id)}),
	})
	return err
}

// DeleteCollection removes an entire collection
func (qc *QdrantClient) DeleteCollection(ctx context.Context, name string) error {
	err := qc.client.DeleteCollection(ctx, name)
	if err != nil {
		return fmt.Errorf("failed to delete collection %s: %w", name, err)
	}
	return nil
}

// GetCollectionInfo returns information about a collection
func (qc *QdrantClient) GetCollectionInfo(ctx context.Context, name string) (*qdrant.CollectionInfo, error) {
	info, err := qc.client.GetCollectionInfo(ctx, name)
	if err != nil {
		return nil, fmt.Errorf("failed to get collection info: %w", err)
	}
	return info, nil
}

// Scroll through all points (for migration/debugging)
func (qc *QdrantClient) Scroll(ctx context.Context, collection string, limit uint64, offset *qdrant.PointId) ([]QdrantSearchResult, error) {
	limit32 := uint32(limit)
	scrollReq := &qdrant.ScrollPoints{
		CollectionName: collection,
		Limit:          &limit32,
		WithPayload:    qdrant.NewWithPayload(true),
	}

	if offset != nil {
		scrollReq.Offset = offset
	}

	results, err := qc.client.Scroll(ctx, scrollReq)
	if err != nil {
		return nil, err
	}

	searchResults := make([]QdrantSearchResult, 0, len(results))
	for _, point := range results {
		payload := make(map[string]interface{})
		for k, v := range point.Payload {
			payload[k] = qdrantValueToGo(v)
		}

		searchResults = append(searchResults, QdrantSearchResult{
			ID:      point.Id.GetUuid(),
			Score:   1.0,
			Payload: payload,
		})
	}

	return searchResults, nil
}

// ScrollAll iterates through all points in a collection using pagination
func (qc *QdrantClient) ScrollAll(ctx context.Context, collection string, pageSize uint64) ([]QdrantSearchResult, error) {
	var allResults []QdrantSearchResult
	var offset *qdrant.PointId

	for {
		results, err := qc.Scroll(ctx, collection, pageSize, offset)
		if err != nil {
			return nil, err
		}

		if len(results) == 0 {
			break
		}

		allResults = append(allResults, results...)

		if uint64(len(results)) < pageSize {
			break
		}

		// Get the last ID as the next offset
		lastResult := results[len(results)-1]
		offset = qdrant.NewID(lastResult.ID)
	}

	return allResults, nil
}

// QdrantSearchResult from Qdrant search (renamed to avoid conflict with search.go)
type QdrantSearchResult struct {
	ID      string
	Score   float64
	Payload map[string]interface{}
}

// qdrantValueToGo converts a Qdrant Value to a Go native value
func qdrantValueToGo(val *qdrant.Value) interface{} {
	if val == nil {
		return nil
	}

	switch val.Kind.(type) {
	case *qdrant.Value_IntegerValue:
		return val.GetIntegerValue()
	case *qdrant.Value_DoubleValue:
		return val.GetDoubleValue()
	case *qdrant.Value_StringValue:
		return val.GetStringValue()
	case *qdrant.Value_BoolValue:
		return val.GetBoolValue()
	case *qdrant.Value_ListValue:
		list := val.GetListValue()
		items := make([]interface{}, len(list.Values))
		for i, v := range list.Values {
			items[i] = qdrantValueToGo(v)
		}
		return items
	case *qdrant.Value_StructValue:
		m := make(map[string]interface{})
		for k, v := range val.GetStructValue().Fields {
			m[k] = qdrantValueToGo(v)
		}
		return m
	}

	return nil
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// BuildFilter creates a Qdrant filter for common queries
func BuildFilter(conditions []FilterCondition) *qdrant.Filter {
	if len(conditions) == 0 {
		return nil
	}

	var mustConditions []*qdrant.Condition
	for _, cond := range conditions {
		switch cond.Op {
		case FilterOpEq, FilterOpMatch:
			if strVal, ok := cond.Value.(string); ok {
				mustConditions = append(mustConditions, qdrant.NewMatch(cond.Field, strVal))
			}
		}
	}

	if len(mustConditions) == 0 {
		return nil
	}

	return &qdrant.Filter{
		Must: mustConditions,
	}
}

// FilterCondition represents a filter condition
type FilterCondition struct {
	Field string
	Op    FilterOperator
	Value interface{}
}

// FilterOperator represents a filter operation
type FilterOperator string

const (
	FilterOpEq    FilterOperator = "eq"
	FilterOpMatch FilterOperator = "match"
)
