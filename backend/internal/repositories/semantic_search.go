package repositories

import (
	"context"
	"fmt"
	"strings"

	qdrant "github.com/qdrant/go-client/qdrant"

	"incident-dashboard/internal/models"
)

// EmbeddingResult holds the vector representation (local copy to avoid import cycle)
type EmbeddingResult struct {
	Vector    []float32
	Model     string
	Provider  string
	TokenCost int
}

// EmbeddingProvider interface for embedding services (avoids import cycle)
type EmbeddingProvider interface {
	GenerateEmbedding(ctx context.Context, text string) (*EmbeddingResult, error)
	GenerateMultiple(ctx context.Context, texts []string) ([]*EmbeddingResult, error)
	GetDimensions() int
	HealthCheck(ctx context.Context) error
}

// SemanticSearchRepository handles semantic search operations using Qdrant
type SemanticSearchRepository struct {
	qdrant     *QdrantClient
	embedding  EmbeddingProvider
	collection string
}

// NewSemanticSearchRepository creates a new SemanticSearchRepository
func NewSemanticSearchRepository(qdrantClient *QdrantClient, embedding EmbeddingProvider) *SemanticSearchRepository {
	return &SemanticSearchRepository{
		qdrant:     qdrantClient,
		embedding:  embedding,
		collection: IncidentCollection,
	}
}

// SetCollection sets which collection to search (e.g., "incidents" or "skills")
func (r *SemanticSearchRepository) SetCollection(name string) {
	r.collection = name
}

// GetCollection returns the current collection name
func (r *SemanticSearchRepository) GetCollection() string {
	return r.collection
}

// SearchByText searches using text query (converts to vector embedding)
func (r *SemanticSearchRepository) SearchByText(ctx context.Context, query string, limit int) ([]SemanticResult, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	// Generate embedding for query
	result, err := r.embedding.GenerateEmbedding(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to generate query embedding: %w", err)
	}

	// Search Qdrant
	qdrantResults, err := r.qdrant.Search(ctx, r.collection, result.Vector, limit, nil)
	if err != nil {
		return nil, fmt.Errorf("semantic search failed: %w", err)
	}

	return r.convertResults(qdrantResults), nil
}

// SearchByVector searches using a pre-computed vector
func (r *SemanticSearchRepository) SearchByVector(ctx context.Context, vector []float32, limit int) ([]SemanticResult, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	qdrantResults, err := r.qdrant.Search(ctx, r.collection, vector, limit, nil)
	if err != nil {
		return nil, fmt.Errorf("vector search failed: %w", err)
	}

	return r.convertResults(qdrantResults), nil
}

// SearchWithFilters searches with additional metadata filters
func (r *SemanticSearchRepository) SearchWithFilters(ctx context.Context, query string, limit int, filters SearchFilters) ([]SemanticResult, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	// Generate embedding
	result, err := r.embedding.GenerateEmbedding(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to generate query embedding: %w", err)
	}

	// Build Qdrant filter
	qdrantFilter := r.buildFilter(filters)

	// Search
	qdrantResults, err := r.qdrant.Search(ctx, r.collection, result.Vector, limit, qdrantFilter)
	if err != nil {
		return nil, fmt.Errorf("filtered semantic search failed: %w", err)
	}

	return r.convertResults(qdrantResults), nil
}

// SearchSimilar finds similar items to a given item by ID
func (r *SemanticSearchRepository) SearchSimilar(ctx context.Context, id string, limit int) ([]SemanticResult, error) {
	if limit <= 0 {
		limit = 10
	}

	// First, scroll to find the point's vector
	results, err := r.qdrant.Scroll(ctx, r.collection, 1000, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to scroll collection: %w", err)
	}

	var targetPayload map[string]interface{}

	for _, result := range results {
		if result.ID == id {
			targetPayload = result.Payload
			break
		}
	}

	if targetPayload == nil {
		return nil, fmt.Errorf("item with ID %s not found in collection", id)
	}

	// Re-search using text reconstruction if available
	text := ""
	if title, ok := targetPayload["title"].(string); ok {
		text = title
	}
	if desc, ok := targetPayload["description"].(string); ok {
		text += ". " + desc
	}

	if text == "" {
		return nil, fmt.Errorf("cannot reconstruct text for similarity search")
	}

	return r.SearchByText(ctx, text, limit+1)
}

// SemanticResult represents a semantic search result with normalized structure
type SemanticResult struct {
	ID       string                 `json:"id"`
	Type     string                 `json:"type"` // "incident" or "skill"
	Title    string                 `json:"title"`
	Excerpt  string                 `json:"excerpt"`
	Score    float64                `json:"score"` // 0-1 similarity score
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// SearchFilters defines metadata filters for semantic search
type SearchFilters struct {
	Status   string   // Filter by incident status (open, investigating, resolved)
	Priority string   // Filter by priority (urgent, normal)
	Severity string   // Filter by severity (critical, high, medium, low)
	Service  string   // Filter by affected service
	Tags     []string // Filter by tags (matches any)
	DateFrom string   // Filter by created_at >= date (ISO format)
	DateTo   string   // Filter by created_at <= date (ISO format)
	Type     string   // Filter by type (incident, skill)
	Category string   // Filter by category (for skills)
}

// IndexIncident indexes an incident for semantic search
func (r *SemanticSearchRepository) IndexIncident(ctx context.Context, incident models.Incident) error {
	// Combine relevant text fields for embedding
	text := r.buildIncidentText(incident)

	// Generate embedding
	result, err := r.embedding.GenerateEmbedding(ctx, text)
	if err != nil {
		return fmt.Errorf("failed to generate embedding: %w", err)
	}

	// Build payload with all searchable metadata
	payload := map[string]interface{}{
		"title":            incident.Title,
		"description":      incident.Description,
		"type":             "incident",
		"status":           string(incident.Status),
		"priority":         string(incident.Priority),
		"severity":         string(incident.Severity),
		"affected_service": incident.AffectedService,
		"tags":             incident.Tags,
		"created_at":       incident.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}

	if incident.Resolution != nil {
		payload["resolution"] = *incident.Resolution
	}
	if incident.AssignedTo != nil {
		payload["assigned_to"] = incident.AssignedTo.String()
	}
	if incident.ResolvedAt != nil {
		payload["resolved_at"] = incident.ResolvedAt.Format("2006-01-02T15:04:05Z")
	}

	return r.qdrant.UpsertPoint(ctx, IncidentCollection, incident.ID.String(), result.Vector, payload)
}

// IndexSkill indexes a skill for semantic search
func (r *SemanticSearchRepository) IndexSkill(ctx context.Context, skill models.Skill) error {
	// Combine text fields for embedding
	text := r.buildSkillText(skill)

	// Generate embedding
	result, err := r.embedding.GenerateEmbedding(ctx, text)
	if err != nil {
		return fmt.Errorf("failed to generate embedding: %w", err)
	}

	// Build payload with all searchable metadata
	payload := map[string]interface{}{
		"title":     skill.Title,
		"content":   skill.Content,
		"type":      "skill",
		"category":  skill.Category,
		"tags":      skill.Tags,
		"created_at": skill.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}

	if skill.Author != "" {
		payload["author"] = skill.Author
	}

	return r.qdrant.UpsertPoint(ctx, SkillCollection, skill.ID, result.Vector, payload)
}

// IndexIncidentBatch indexes multiple incidents in batch for efficiency
func (r *SemanticSearchRepository) IndexIncidentBatch(ctx context.Context, incidents []models.Incident) error {
	if len(incidents) == 0 {
		return nil
	}

	// Generate embeddings for all incidents
	texts := make([]string, len(incidents))
	for i, incident := range incidents {
		texts[i] = r.buildIncidentText(incident)
	}

	results, err := r.embedding.GenerateMultiple(ctx, texts)
	if err != nil {
		return fmt.Errorf("failed to generate embeddings: %w", err)
	}

	// Build points for batch upsert
	points := make([]*qdrant.PointStruct, 0, len(incidents))
	for i, incident := range incidents {
		embedding := results[i]
		if embedding == nil {
			continue
		}

		payload := map[string]interface{}{
			"title":            incident.Title,
			"description":      incident.Description,
			"type":             "incident",
			"status":           string(incident.Status),
			"priority":         string(incident.Priority),
			"severity":         string(incident.Severity),
			"affected_service": incident.AffectedService,
			"tags":             incident.Tags,
			"created_at":       incident.CreatedAt.Format("2006-01-02T15:04:05Z"),
		}

		if incident.Resolution != nil {
			payload["resolution"] = *incident.Resolution
		}

		points = append(points, &qdrant.PointStruct{
			Id:      qdrant.NewID(incident.ID.String()),
			Vectors: qdrant.NewVectorsDense(embedding.Vector),
			Payload: qdrant.NewValueMap(payload),
		})
	}

	return r.qdrant.UpsertPoints(ctx, IncidentCollection, points)
}

// IndexSkillBatch indexes multiple skills in batch for efficiency
func (r *SemanticSearchRepository) IndexSkillBatch(ctx context.Context, skills []models.Skill) error {
	if len(skills) == 0 {
		return nil
	}

	// Generate embeddings for all skills
	texts := make([]string, len(skills))
	for i, skill := range skills {
		texts[i] = r.buildSkillText(skill)
	}

	results, err := r.embedding.GenerateMultiple(ctx, texts)
	if err != nil {
		return fmt.Errorf("failed to generate embeddings: %w", err)
	}

	// Build points for batch upsert
	points := make([]*qdrant.PointStruct, 0, len(skills))
	for i, skill := range skills {
		embedding := results[i]
		if embedding == nil {
			continue
		}

		payload := map[string]interface{}{
			"title":     skill.Title,
			"content":   skill.Content,
			"type":      "skill",
			"category":  skill.Category,
			"tags":      skill.Tags,
			"created_at": skill.CreatedAt.Format("2006-01-02T15:04:05Z"),
		}

		if skill.Author != "" {
			payload["author"] = skill.Author
		}

		points = append(points, &qdrant.PointStruct{
			Id:      qdrant.NewID(skill.ID),
			Vectors: qdrant.NewVectorsDense(embedding.Vector),
			Payload: qdrant.NewValueMap(payload),
		})
	}

	return r.qdrant.UpsertPoints(ctx, SkillCollection, points)
}

// DeleteFromIndex removes an item from the semantic index
func (r *SemanticSearchRepository) DeleteFromIndex(ctx context.Context, collection, id string) error {
	return r.qdrant.DeletePoint(ctx, collection, id)
}

// DeleteIncident removes an incident from the semantic index
func (r *SemanticSearchRepository) DeleteIncident(ctx context.Context, id string) error {
	return r.DeleteFromIndex(ctx, IncidentCollection, id)
}

// DeleteSkill removes a skill from the semantic index
func (r *SemanticSearchRepository) DeleteSkill(ctx context.Context, id string) error {
	return r.DeleteFromIndex(ctx, SkillCollection, id)
}

// EnsureCollections creates the necessary collections if they don't exist
func (r *SemanticSearchRepository) EnsureCollections(ctx context.Context) error {
	if err := r.qdrant.EnsureCollection(ctx, IncidentCollection); err != nil {
		return fmt.Errorf("failed to ensure %s collection: %w", IncidentCollection, err)
	}
	if err := r.qdrant.EnsureCollection(ctx, SkillCollection); err != nil {
		return fmt.Errorf("failed to ensure %s collection: %w", SkillCollection, err)
	}
	return nil
}

// buildIncidentText combines incident fields into a searchable text
func (r *SemanticSearchRepository) buildIncidentText(incident models.Incident) string {
	var parts []string

	if incident.Title != "" {
		parts = append(parts, incident.Title)
	}
	if incident.Description != "" {
		parts = append(parts, incident.Description)
	}
	if incident.AffectedService != "" {
		parts = append(parts, "Service: "+incident.AffectedService)
	}
	if len(incident.Tags) > 0 {
		parts = append(parts, "Tags: "+strings.Join(incident.Tags, ", "))
	}
	if incident.Resolution != nil && *incident.Resolution != "" {
		parts = append(parts, "Resolution: "+*incident.Resolution)
	}

	return strings.Join(parts, ". ")
}

// buildSkillText combines skill fields into a searchable text
func (r *SemanticSearchRepository) buildSkillText(skill models.Skill) string {
	var parts []string

	if skill.Title != "" {
		parts = append(parts, skill.Title)
	}
	if skill.Content != "" {
		parts = append(parts, skill.Content)
	}
	if skill.Category != "" {
		parts = append(parts, "Category: "+skill.Category)
	}
	if len(skill.Tags) > 0 {
		parts = append(parts, "Tags: "+strings.Join(skill.Tags, ", "))
	}

	return strings.Join(parts, ". ")
}

// convertResults transforms Qdrant QdrantSearchResults into SemanticResults
func (r *SemanticSearchRepository) convertResults(results []QdrantSearchResult) []SemanticResult {
	if len(results) == 0 {
		return []SemanticResult{}
	}

	semanticResults := make([]SemanticResult, len(results))

	for i, result := range results {
		// Extract common fields from payload
		title := ""
		if t, ok := result.Payload["title"].(string); ok {
			title = t
		}

		// Build excerpt from description or content
		excerpt := ""
		for _, field := range []string{"description", "content"} {
			if desc, ok := result.Payload[field].(string); ok && desc != "" {
				if len(desc) > 200 {
					excerpt = desc[:200] + "..."
				} else {
					excerpt = desc
				}
				break
			}
		}

		// Determine type from payload
		objType := "unknown"
		if t, ok := result.Payload["type"].(string); ok {
			objType = t
		}

		// Collect metadata (exclude common text fields)
		metadata := make(map[string]interface{})
		for k, v := range result.Payload {
			switch k {
			case "title", "description", "content":
				// Skip - these are in the main fields
			default:
				metadata[k] = v
			}
		}

		semanticResults[i] = SemanticResult{
			ID:       result.ID,
			Type:     objType,
			Title:    title,
			Excerpt:  excerpt,
			Score:    result.Score,
			Metadata: metadata,
		}
	}

	return semanticResults
}

// buildFilter constructs a Qdrant filter from SearchFilters
func (r *SemanticSearchRepository) buildFilter(filters SearchFilters) *qdrant.Filter {
	var mustConditions []*qdrant.Condition

	// Status filter
	if filters.Status != "" {
		mustConditions = append(mustConditions, qdrant.NewMatch("status", filters.Status))
	}

	// Priority filter
	if filters.Priority != "" {
		mustConditions = append(mustConditions, qdrant.NewMatch("priority", filters.Priority))
	}

	// Severity filter
	if filters.Severity != "" {
		mustConditions = append(mustConditions, qdrant.NewMatch("severity", filters.Severity))
	}

	// Service filter
	if filters.Service != "" {
		mustConditions = append(mustConditions, qdrant.NewMatch("affected_service", filters.Service))
	}

	// Category filter (for skills)
	if filters.Category != "" {
		mustConditions = append(mustConditions, qdrant.NewMatch("category", filters.Category))
	}

	// Type filter
	if filters.Type != "" {
		mustConditions = append(mustConditions, qdrant.NewMatch("type", filters.Type))
	}

	// Tags filter (matches any of the provided tags)
	if len(filters.Tags) > 0 {
		for _, tag := range filters.Tags {
			mustConditions = append(mustConditions, qdrant.NewMatch("tags", tag))
		}
	}

	// Date range filter - simplified (date filtering can be complex with string vs timestamp)
	// For now, we skip date filtering as it requires careful timestamp handling
	_ = filters.DateFrom
	_ = filters.DateTo

	if len(mustConditions) == 0 {
		return nil
	}

	return &qdrant.Filter{
		Must: mustConditions,
	}
}

// HealthCheck verifies the semantic search components are accessible
func (r *SemanticSearchRepository) HealthCheck(ctx context.Context) error {
	// Check Qdrant connection
	if err := r.qdrant.Ping(ctx); err != nil {
		return fmt.Errorf("Qdrant health check failed: %w", err)
	}

	// Check embedding service
	if err := r.embedding.HealthCheck(ctx); err != nil {
		return fmt.Errorf("embedding service health check failed: %w", err)
	}

	return nil
}

// GetStats returns statistics about the semantic search index
func (r *SemanticSearchRepository) GetStats(ctx context.Context) (*SemanticSearchStats, error) {
	incidentInfo, err := r.qdrant.GetCollectionInfo(ctx, IncidentCollection)
	if err != nil {
		return nil, fmt.Errorf("failed to get incidents collection info: %w", err)
	}

	skillInfo, err := r.qdrant.GetCollectionInfo(ctx, SkillCollection)
	if err != nil {
		return nil, fmt.Errorf("failed to get skills collection info: %w", err)
	}

	incidentCount := uint64(0)
	if incidentInfo.PointsCount != nil {
		incidentCount = incidentInfo.GetPointsCount()
	}

	skillCount := uint64(0)
	if skillInfo.PointsCount != nil {
		skillCount = skillInfo.GetPointsCount()
	}

	return &SemanticSearchStats{
		IncidentCount: int(incidentCount),
		SkillCount:    int(skillCount),
		VectorSize:    r.embedding.GetDimensions(),
	}, nil
}

// SemanticSearchStats holds statistics about the semantic search index
type SemanticSearchStats struct {
	IncidentCount int `json:"incident_count"`
	SkillCount    int `json:"skill_count"`
	VectorSize    int `json:"vector_size"`
}
