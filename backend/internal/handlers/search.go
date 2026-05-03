package handlers

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"incident-dashboard/internal/repositories"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// SearchHandler handles search-related HTTP requests
type SearchHandler struct {
	fullTextRepo *repositories.SearchRepository
	semanticRepo *repositories.SemanticSearchRepository
	incidentRepo *repositories.IncidentRepository
	timeout      time.Duration
}

// NewSearchHandler creates a new SearchHandler
func NewSearchHandler(
	fullTextRepo *repositories.SearchRepository,
	semanticRepo *repositories.SemanticSearchRepository,
	incidentRepo *repositories.IncidentRepository,
) *SearchHandler {
	return &SearchHandler{
		fullTextRepo: fullTextRepo,
		semanticRepo: semanticRepo,
		incidentRepo: incidentRepo,
		timeout:      2 * time.Second, // 2 second timeout per requirements
	}
}

// parseLimit parses limit parameter with default value
func parseLimit(r *http.Request, defaultLimit, maxLimit int) int {
	l := r.URL.Query().Get("limit")
	if l == "" {
		return defaultLimit
	}
	parsed, err := strconv.Atoi(l)
	if err != nil || parsed <= 0 {
		return defaultLimit
	}
	if parsed > maxLimit {
		return maxLimit
	}
	return parsed
}

// UnifiedSearch godoc
// @Summary Unified search
// @Description Perform unified search combining full-text and semantic search
// @Tags search
// @Produce json
// @Security BearerAuth
// @Param q query string true "Search query string"
// @Param type query string false "Search type: incidents, skills, or all (default: all)"
// @Param limit query int false "Maximum number of results (default: 20, max: 100)"
// @Success 200 {object} UnifiedSearchResponse "Search results with combined scoring"
// @Failure 400 {object} map[string]string "Search query required"
// @Failure 401 {object} map[string]string "Not authenticated"
// @Failure 500 {object} map[string]string "Search failed"
// @Router /api/search [get]
func (h *SearchHandler) UnifiedSearch(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" {
		respondError(w, http.StatusBadRequest, "search_query_required", "Search query is required")
		return
	}

	// Parse parameters
	searchType := r.URL.Query().Get("type") // "incidents", "skills", or "all"
	if searchType == "" {
		searchType = "all"
	}

	limit := parseLimit(r, 20, 100)

	// Create context with timeout
	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	// Run full-text and semantic search in parallel
	type fullTextResult struct {
		results []repositories.SearchResult
		err     error
	}
	type semanticResult struct {
		results []repositories.SemanticResult
		err     error
	}

	fullTextChan := make(chan fullTextResult, 1)
	semanticChan := make(chan semanticResult, 1)

	// Full-text search
	go func() {
		var results []repositories.SearchResult
		var err error

		switch searchType {
		case "incidents":
			results, err = h.fullTextRepo.SearchIncidents(ctx, query, limit)
		case "skills":
			results, err = h.fullTextRepo.SearchSkills(ctx, query, limit)
		default: // "all"
			results, err = h.fullTextRepo.FullTextSearch(ctx, query, limit)
		}

		fullTextChan <- fullTextResult{results: results, err: err}
	}()

	// Semantic search (if semantic repo is available)
	go func() {
		if h.semanticRepo == nil {
			semanticChan <- semanticResult{results: []repositories.SemanticResult{}, err: nil}
			return
		}

		results, err := h.semanticRepo.SearchByText(ctx, query, limit)
		semanticChan <- semanticResult{results: results, err: err}
	}()

	// Collect results
	fullTextRes := <-fullTextChan
	semanticRes := <-semanticChan

	// Handle errors (but continue with available results)
	if fullTextRes.err != nil {
		respondError(w, http.StatusInternalServerError, "fulltext_search_failed", "Full-text search failed")
		return
	}
	if semanticRes.err != nil {
		// Log but continue with full-text results only
		semanticRes.results = []repositories.SemanticResult{}
	}

	// Merge and score results
	mergedResults := h.mergeAndScoreResults(fullTextRes.results, semanticRes.results, limit)

	// Build response
	response := UnifiedSearchResponse{
		Query:      query,
		Results:    mergedResults,
		Total:      len(mergedResults),
		SearchedAt: time.Now().Format(time.RFC3339),
		Metadata: UnifiedSearchMetadata{
			FullTextResults: len(fullTextRes.results),
			SemanticResults: len(semanticRes.results),
		},
	}

	respondJSON(w, http.StatusOK, response)
}

// mergeAndScoreResults combines full-text and semantic results with weighted scoring
// Scoring: 40% semantic + 40% full-text + 20% graph (simplified for MVP)
func (h *SearchHandler) mergeAndScoreResults(
	fullTextResults []repositories.SearchResult,
	semanticResults []repositories.SemanticResult,
	limit int,
) []UnifiedSearchResult {
	// Build result map for deduplication and scoring
	type scoredResult struct {
		result UnifiedSearchResult
		hasFT  bool
		hasSem bool
	}

	resultMap := make(map[string]*scoredResult)

	// Process full-text results
	maxFTScore := 0.0
	for _, result := range fullTextResults {
		if result.Score > maxFTScore {
			maxFTScore = result.Score
		}
	}

	for _, result := range fullTextResults {
		key := result.Type + ":" + result.ID
		normalizedScore := 0.0
		if maxFTScore > 0 {
			normalizedScore = result.Score / maxFTScore
		}

		resultMap[key] = &scoredResult{
			result: UnifiedSearchResult{
				ID:        result.ID,
				Type:      result.Type,
				Title:     result.Title,
				Excerpt:   result.Excerpt,
				Highlight: result.Highlight,
				Score:     normalizedScore * 0.4, // 40% weight for full-text
				Sources:   []string{"fulltext"},
			},
			hasFT: true,
		}
	}

	// Process semantic results
	for _, result := range semanticResults {
		key := result.Type + ":" + result.ID

		if existing, ok := resultMap[key]; ok {
			// Already in full-text, boost score
			existing.hasSem = true
			existing.result.Score += result.Score * 0.4 // 40% weight for semantic
			existing.result.Sources = append(existing.result.Sources, "semantic")
		} else {
			// Semantic only result
			resultMap[key] = &scoredResult{
				result: UnifiedSearchResult{
					ID:      result.ID,
					Type:    result.Type,
					Title:   result.Title,
					Excerpt: result.Excerpt,
					Score:   result.Score * 0.4, // 40% weight for semantic
					Sources: []string{"semantic"},
				},
				hasSem: true,
			}
		}
	}

	// Sort and limit results
	sortedResults := make([]UnifiedSearchResult, 0, len(resultMap))
	for _, sr := range resultMap {
		// Add 20% bonus for having both sources (simplified graph signal)
		if sr.hasFT && sr.hasSem {
			sr.result.Score += 0.2
		}
		sortedResults = append(sortedResults, sr.result)
	}

	// Sort by score descending using simple bubble sort (small list)
	for i := 0; i < len(sortedResults)-1; i++ {
		for j := i + 1; j < len(sortedResults); j++ {
			if sortedResults[j].Score > sortedResults[i].Score {
				sortedResults[i], sortedResults[j] = sortedResults[j], sortedResults[i]
			}
		}
	}

	if len(sortedResults) > limit {
		sortedResults = sortedResults[:limit]
	}

	return sortedResults
}

// RelatedIncidents godoc
// @Summary Find related incidents
// @Description Find incidents similar to the given incident using semantic search
// @Tags search
// @Produce json
// @Security BearerAuth
// @Param id path string true "Source incident ID (UUID)"
// @Param limit query int false "Maximum results (default: 10, max: 50)"
// @Success 200 {object} RelatedIncidentsResponse "Related incidents with similarity scores"
// @Failure 400 {object} map[string]string "Invalid incident ID"
// @Failure 401 {object} map[string]string "Not authenticated"
// @Failure 404 {object} map[string]string "Incident not found"
// @Failure 503 {object} map[string]string "Semantic search unavailable"
// @Router /api/search/related/{id} [get]
func (h *SearchHandler) RelatedIncidents(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		respondError(w, http.StatusBadRequest, "id_required", "Incident ID is required")
		return
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_id", "Invalid incident ID format")
		return
	}

	limit := parseLimit(r, 10, 50)

	// Create context with timeout
	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	// Get the source incident first
	incident, err := h.incidentRepo.GetByID(id)
	if err != nil {
		respondError(w, http.StatusNotFound, "incident_not_found", "Incident not found")
		return
	}

	// Use semantic search to find similar incidents
	if h.semanticRepo == nil {
		respondError(w, http.StatusServiceUnavailable, "semantic_search_unavailable", "Semantic search is not available")
		return
	}

	// Build search query from incident title and description
	searchQuery := incident.Title
	if incident.Description != "" {
		searchQuery += ". " + incident.Description
	}

	// Search for similar incidents
	semanticResults, err := h.semanticRepo.SearchByText(ctx, searchQuery, limit+1)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "similarity_search_failed", "Failed to find related incidents")
		return
	}

	// Filter out the source incident itself
	results := make([]repositories.SemanticResult, 0, len(semanticResults))
	for _, result := range semanticResults {
		if result.ID == idStr && result.Type == "incident" {
			continue
		}
		results = append(results, result)
		if len(results) >= limit {
			break
		}
	}

	// Convert to response format
	responseResults := make([]RelatedIncidentResult, len(results))
	for i, result := range results {
		responseResults[i] = RelatedIncidentResult{
			ID:      result.ID,
			Title:   result.Title,
			Excerpt: result.Excerpt,
			Score:   result.Score,
			Metadata: result.Metadata,
		}
	}

	// Build response
	response := RelatedIncidentsResponse{
		SourceID:    idStr,
		SourceTitle: incident.Title,
		Results:     responseResults,
		Total:       len(results),
		SearchedAt:  time.Now().Format(time.RFC3339),
	}

	respondJSON(w, http.StatusOK, response)
}

// GetSuggestions godoc
// @Summary Get search suggestions
// @Description Returns auto-complete suggestions based on partial query
// @Tags search
// @Produce json
// @Security BearerAuth
// @Param q query string true "Partial search query (min 2 characters)"
// @Param limit query int false "Maximum suggestions (default: 10, max: 20)"
// @Success 200 {object} SuggestionsResponse "List of suggestions"
// @Failure 401 {object} map[string]string "Not authenticated"
// @Failure 500 {object} map[string]string "Failed to get suggestions"
// @Router /api/search/suggestions [get]
func (h *SearchHandler) GetSuggestions(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" || len(query) < 2 {
		respondJSON(w, http.StatusOK, SuggestionsResponse{Suggestions: []string{}})
		return
	}

	limit := parseLimit(r, 10, 20)

	ctx, cancel := context.WithTimeout(r.Context(), 500*time.Millisecond)
	defer cancel()

	suggestions, err := h.fullTextRepo.GetSuggestions(ctx, query, limit)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "suggestions_failed", "Failed to get suggestions")
		return
	}

	respondJSON(w, http.StatusOK, SuggestionsResponse{Suggestions: suggestions})
}

// GetSearchStats godoc
// @Summary Get search statistics
// @Description Returns statistics about indexed content for search
// @Tags search
// @Produce json
// @Security BearerAuth
// @Success 200 {object} SearchStatsResponse "Search index statistics"
// @Failure 401 {object} map[string]string "Not authenticated"
// @Failure 500 {object} map[string]string "Failed to get statistics"
// @Router /api/search/stats [get]
func (h *SearchHandler) GetSearchStats(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	// Get full-text search stats
	ftStats, err := h.fullTextRepo.GetSearchStats(ctx)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "stats_failed", "Failed to get search statistics")
		return
	}

	stats := SearchStatsResponse{
		FullText: FullTextStats{
			IndexedIncidents: ftStats.TotalIndexedIncidents,
			IndexedSkills:    ftStats.TotalIndexedSkills,
		},
	}

	// Get semantic search stats if available
	if h.semanticRepo != nil {
		if semStats, err := h.semanticRepo.GetStats(ctx); err == nil {
			stats.Semantic = &SemanticStats{
				IndexedIncidents: semStats.IncidentCount,
				IndexedSkills:    semStats.SkillCount,
				VectorSize:       semStats.VectorSize,
			}
		}
	}

	respondJSON(w, http.StatusOK, stats)
}

// =============================================================================
// RESPONSE MODELS (with Swagger annotations)
// =============================================================================

// UnifiedSearchResponse godoc
// @Description Response containing unified search results with combined scoring
type UnifiedSearchResponse struct {
	Query      string                 `json:"query"`
	Results    []UnifiedSearchResult  `json:"results"`
	Total      int                    `json:"total"`
	SearchedAt string                 `json:"searched_at"`
	Metadata   UnifiedSearchMetadata  `json:"metadata"`
}

// UnifiedSearchResult godoc
// @Description A single result in unified search with combined scoring
type UnifiedSearchResult struct {
	ID        string   `json:"id"`
	Type      string   `json:"type"` // "incident" or "skill"
	Title     string   `json:"title"`
	Excerpt   string   `json:"excerpt"`
	Highlight string   `json:"highlight,omitempty"`
	Score     float64  `json:"score"` // Combined score (0-1)
	Sources   []string `json:"sources"` // Which search methods contributed
}

// UnifiedSearchMetadata godoc
// @Description Metadata about the search execution
type UnifiedSearchMetadata struct {
	FullTextResults int `json:"full_text_results"`
	SemanticResults int `json:"semantic_results"`
}

// RelatedIncidentsResponse godoc
// @Description Response containing incidents similar to the source incident
type RelatedIncidentsResponse struct {
	SourceID    string                   `json:"source_id"`
	SourceTitle string                   `json:"source_title"`
	Results     []RelatedIncidentResult  `json:"results"`
	Total       int                      `json:"total"`
	SearchedAt  string                   `json:"searched_at"`
}

// RelatedIncidentResult godoc
// @Description A single related incident result
type RelatedIncidentResult struct {
	ID       string                 `json:"id"`
	Title    string                 `json:"title"`
	Excerpt  string                 `json:"excerpt"`
	Score    float64                `json:"score"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// SuggestionsResponse godoc
// @Description Auto-complete suggestions response
type SuggestionsResponse struct {
	Suggestions []string `json:"suggestions"`
}

// SearchStatsResponse godoc
// @Description Search index statistics
type SearchStatsResponse struct {
	FullText FullTextStats  `json:"full_text"`
	Semantic *SemanticStats `json:"semantic,omitempty"`
}

// FullTextStats godoc
// @Description Full-text search index statistics
type FullTextStats struct {
	IndexedIncidents int `json:"indexed_incidents"`
	IndexedSkills    int `json:"indexed_skills"`
}

// SemanticStats godoc
// @Description Semantic search index statistics
type SemanticStats struct {
	IndexedIncidents int `json:"indexed_incidents"`
	IndexedSkills    int `json:"indexed_skills"`
	VectorSize       int `json:"vector_size"`
}