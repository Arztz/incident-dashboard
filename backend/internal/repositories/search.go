package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// =============================================================================
// SEARCH RESULT MODELS
// =============================================================================

// SearchResult represents a single search result from full-text search
type SearchResult struct {
	ID        string  `json:"id"`
	Type      string  `json:"type"` // "incident" or "skill"
	Title     string  `json:"title"`
	Excerpt   string  `json:"excerpt"`
	Score     float64 `json:"score"`
	Highlight string  `json:"highlight,omitempty"`
}

// SearchResponse represents the unified search response
type SearchResponse struct {
	Query      string         `json:"query"`
	Results    []SearchResult `json:"results"`
	Total      int            `json:"total"`
	SearchedAt string         `json:"searched_at"`
}

// =============================================================================
// FULL-TEXT SEARCH REPOSITORY
// =============================================================================

// SearchRepository handles full-text search operations
type SearchRepository struct {
	db *sql.DB
}

// NewSearchRepository creates a new SearchRepository
func NewSearchRepository(db *sql.DB) *SearchRepository {
	return &SearchRepository{db: db}
}

// =============================================================================
// INCIDENTS FULL-TEXT SEARCH
// =============================================================================

// SearchIncidents performs full-text search on incidents table
// Uses PostgreSQL TSVECTOR with GIN index for efficient searching
func (r *SearchRepository) SearchIncidents(ctx context.Context, query string, limit int) ([]SearchResult, error) {
	if query == "" {
		return nil, nil
	}

	sanitized := sanitizeSearchQuery(query)
	if sanitized == "" {
		return nil, nil
	}

	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}

	sqlQuery := `
		SELECT 
			id,
			title,
			COALESCE(description, '') as description,
			ts_rank(search_vector, query) as rank,
			ts_headline(
				'english',
				COALESCE(title, '') || ' ' || COALESCE(description, ''),
				query,
				'MaxWords=50, MinWords=20, StartSel=<mark>, StopSel=</mark>, MaxFragments=2'
			) as highlight
		FROM incidents, to_tsquery('english', $1) query
		WHERE search_vector @@ query
		ORDER BY rank DESC
		LIMIT $2
	`

	rows, err := r.db.QueryContext(ctx, sqlQuery, sanitized, limit)
	if err != nil {
		return nil, fmt.Errorf("incident full-text search failed: %w", err)
	}
	defer rows.Close()

	results := []SearchResult{}
	for rows.Next() {
		var sr SearchResult
		var description string
		err := rows.Scan(&sr.ID, &sr.Title, &description, &sr.Score, &sr.Highlight)
		if err != nil {
			return nil, err
		}
		sr.Type = "incident"
		// Limit excerpt to 200 characters
		if len(description) > 200 {
			sr.Excerpt = description[:200] + "..."
		} else {
			sr.Excerpt = description
		}
		results = append(results, sr)
	}

	return results, nil
}

// =============================================================================
// SKILLS FULL-TEXT SEARCH
// =============================================================================

// SearchSkills performs full-text search on skills table
func (r *SearchRepository) SearchSkills(ctx context.Context, query string, limit int) ([]SearchResult, error) {
	if query == "" {
		return nil, nil
	}

	sanitized := sanitizeSearchQuery(query)
	if sanitized == "" {
		return nil, nil
	}

	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}

	sqlQuery := `
		SELECT 
			id,
			title,
			COALESCE(content, '') as content,
			ts_rank(search_vector, query) as rank,
			ts_headline(
				'english',
				COALESCE(title, '') || ' ' || COALESCE(content, ''),
				query,
				'MaxWords=50, MinWords=20, StartSel=<mark>, StopSel=</mark>, MaxFragments=2'
			) as highlight
		FROM skills, to_tsquery('english', $1) query
		WHERE search_vector @@ query
		ORDER BY rank DESC
		LIMIT $2
	`

	rows, err := r.db.QueryContext(ctx, sqlQuery, sanitized, limit)
	if err != nil {
		return nil, fmt.Errorf("skill full-text search failed: %w", err)
	}
	defer rows.Close()

	results := []SearchResult{}
	for rows.Next() {
		var sr SearchResult
		var content string
		err := rows.Scan(&sr.ID, &sr.Title, &content, &sr.Score, &sr.Highlight)
		if err != nil {
			return nil, err
		}
		sr.Type = "skill"
		// Limit excerpt to 200 characters
		if len(content) > 200 {
			sr.Excerpt = content[:200] + "..."
		} else {
			sr.Excerpt = content
		}
		results = append(results, sr)
	}

	return results, nil
}

// =============================================================================
// UNIFIED SEARCH (Incidents + Skills)
// =============================================================================

// FullTextSearch performs unified full-text search across incidents and skills
// Returns combined results sorted by relevance score
func (r *SearchRepository) FullTextSearch(ctx context.Context, query string, limit int) ([]SearchResult, error) {
	if query == "" {
		return nil, nil
	}

	sanitized := sanitizeSearchQuery(query)
	if sanitized == "" {
		return nil, nil
	}

	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}

	// Unified search query using UNION ALL
	// Both incidents and skills are searched with the same query
	// Results are combined and ranked by ts_rank
	sqlQuery := `
		WITH search_results AS (
			SELECT 
				id,
				'incident' as type,
				title,
				COALESCE(description, '') as description,
				ts_rank(search_vector, query) as rank,
				ts_headline(
					'english',
					COALESCE(title, '') || ' ' || COALESCE(description, ''),
					query,
					'MaxWords=50, MinWords=20, StartSel=<mark>, StopSel=</mark>, MaxFragments=2'
				) as highlight
			FROM incidents, to_tsquery('english', $1) query
			WHERE search_vector @@ query
			
			UNION ALL
			
			SELECT 
				id,
				'skill' as type,
				title,
				COALESCE(content, '') as content,
				ts_rank(search_vector, query) as rank,
				ts_headline(
					'english',
					COALESCE(title, '') || ' ' || COALESCE(content, ''),
					query,
					'MaxWords=50, MinWords=20, StartSel=<mark>, StopSel=</mark>, MaxFragments=2'
				) as highlight
			FROM skills, to_tsquery('english', $1) query
			WHERE search_vector @@ query
		)
		SELECT 
			id, 
			type, 
			title, 
			LEFT(COALESCE(description, content), 200) as excerpt,
			rank as score, 
			highlight
		FROM search_results
		ORDER BY score DESC
		LIMIT $2
	`

	rows, err := r.db.QueryContext(ctx, sqlQuery, sanitized, limit)
	if err != nil {
		return nil, fmt.Errorf("full-text search failed: %w", err)
	}
	defer rows.Close()

	results := []SearchResult{}
	for rows.Next() {
		var sr SearchResult
		err := rows.Scan(&sr.ID, &sr.Type, &sr.Title, &sr.Excerpt, &sr.Score, &sr.Highlight)
		if err != nil {
			return nil, err
		}
		results = append(results, sr)
	}

	return results, nil
}

// =============================================================================
// SEARCH BY TAGS
// =============================================================================

// SearchByTags performs full-text search filtered by tags
// Returns incidents and skills that match both the query and specified tags
func (r *SearchRepository) SearchByTags(ctx context.Context, query string, tags []string, limit int) ([]SearchResult, error) {
	if query == "" && len(tags) == 0 {
		return nil, nil
	}

	results := []SearchResult{}

	// Search incidents if query is provided
	if query != "" {
		sanitized := sanitizeSearchQuery(query)
		if sanitized != "" {
			incidentResults, err := r.searchIncidentsWithTags(ctx, sanitized, tags, limit)
			if err != nil {
				return nil, err
			}
			results = append(results, incidentResults...)
		}
	}

	// Search skills if query is provided
	if query != "" {
		sanitized := sanitizeSearchQuery(query)
		if sanitized != "" {
			skillResults, err := r.searchSkillsWithTags(ctx, sanitized, tags, limit)
			if err != nil {
				return nil, err
			}
			results = append(results, skillResults...)
		}
	}

	// Deduplicate and limit results
	results = deduplicateResults(results, limit)

	return results, nil
}

// searchIncidentsWithTags searches incidents with both query and tag filter
func (r *SearchRepository) searchIncidentsWithTags(ctx context.Context, query string, tags []string, limit int) ([]SearchResult, error) {
	if len(tags) == 0 {
		return r.SearchIncidents(ctx, query, limit)
	}

	sqlQuery := `
		SELECT 
			id,
			title,
			COALESCE(description, '') as description,
			ts_rank(search_vector, query) as rank,
			ts_headline(
				'english',
				COALESCE(title, '') || ' ' || COALESCE(description, ''),
				query,
				'MaxWords=50, MinWords=20, StartSel=<mark>, StopSel=</mark>'
			) as highlight
		FROM incidents, to_tsquery('english', $1) query
		WHERE search_vector @@ query
		  AND tags && $2
		ORDER BY rank DESC
		LIMIT $3
	`

	rows, err := r.db.QueryContext(ctx, sqlQuery, query, pq.Array(tags), limit)
	if err != nil {
		return nil, fmt.Errorf("incident tag search failed: %w", err)
	}
	defer rows.Close()

	results := []SearchResult{}
	for rows.Next() {
		var sr SearchResult
		var description string
		err := rows.Scan(&sr.ID, &sr.Title, &description, &sr.Score, &sr.Highlight)
		if err != nil {
			return nil, err
		}
		sr.Type = "incident"
		if len(description) > 200 {
			sr.Excerpt = description[:200] + "..."
		} else {
			sr.Excerpt = description
		}
		results = append(results, sr)
	}

	return results, nil
}

// searchSkillsWithTags searches skills with both query and tag filter
func (r *SearchRepository) searchSkillsWithTags(ctx context.Context, query string, tags []string, limit int) ([]SearchResult, error) {
	if len(tags) == 0 {
		return r.SearchSkills(ctx, query, limit)
	}

	sqlQuery := `
		SELECT 
			id,
			title,
			COALESCE(content, '') as content,
			ts_rank(search_vector, query) as rank,
			ts_headline(
				'english',
				COALESCE(title, '') || ' ' || COALESCE(content, ''),
				query,
				'MaxWords=50, MinWords=20, StartSel=<mark>, StopSel=</mark>'
			) as highlight
		FROM skills, to_tsquery('english', $1) query
		WHERE search_vector @@ query
		  AND tags && $2
		ORDER BY rank DESC
		LIMIT $3
	`

	rows, err := r.db.QueryContext(ctx, sqlQuery, query, pq.Array(tags), limit)
	if err != nil {
		return nil, fmt.Errorf("skill tag search failed: %w", err)
	}
	defer rows.Close()

	results := []SearchResult{}
	for rows.Next() {
		var sr SearchResult
		var content string
		err := rows.Scan(&sr.ID, &sr.Title, &content, &sr.Score, &sr.Highlight)
		if err != nil {
			return nil, err
		}
		sr.Type = "skill"
		if len(content) > 200 {
			sr.Excerpt = content[:200] + "..."
		} else {
			sr.Excerpt = content
		}
		results = append(results, sr)
	}

	return results, nil
}

// =============================================================================
// UTILITY FUNCTIONS
// =============================================================================

// sanitizeSearchQuery converts user input to a safe tsquery string
// Removes special characters that could break tsquery syntax
func sanitizeSearchQuery(query string) string {
	// Trim whitespace
	query = strings.TrimSpace(query)
	if query == "" {
		return ""
	}

	// Remove characters that break tsquery syntax
	// These characters have special meaning in tsquery: ' & | ! ( ) : *
	replacements := map[rune]rune{
		'\'': ' ',
		'&':  ' ',
		'|':  ' ',
		'!':  ' ',
		'(':  ' ',
		')':  ' ',
		':':  ' ',
		'*':  ' ',
	}

	var sanitized strings.Builder
	sanitized.Grow(len(query))
	for _, r := range query {
		if replacement, ok := replacements[r]; ok {
			sanitized.WriteRune(replacement)
		} else {
			sanitized.WriteRune(r)
		}
	}

	query = strings.TrimSpace(sanitized.String())
	if query == "" {
		return ""
	}

	// Split into words and join with & for AND matching
	// This makes all words required in results (semantic AND search)
	words := strings.Fields(query)
	if len(words) == 0 {
		return ""
	}

	// For single word, return as-is
	if len(words) == 1 {
		// Escape remaining special chars
		return escapeTsqueryWord(words[0])
	}

	// Join multiple words with & for AND search
	return strings.Join(words, " & ")
}

// escapeTsqueryWord escapes a single word for tsquery
func escapeTsqueryWord(word string) string {
	// Remove any remaining special characters
	word = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '-' || r == '_' {
			return r
		}
		return -1
	}, word)

	return word
}

// deduplicateResults removes duplicate IDs and limits results
func deduplicateResults(results []SearchResult, limit int) []SearchResult {
	seen := make(map[string]bool)
	deduped := make([]SearchResult, 0, len(results))

	for _, result := range results {
		key := result.Type + ":" + result.ID
		if !seen[key] {
			seen[key] = true
			deduped = append(deduped, result)
			if len(deduped) >= limit {
				break
			}
		}
	}

	return deduped
}

// =============================================================================
// SUGGESTIONS (AUTO-COMPLETE)
// =============================================================================

// GetSuggestions returns search suggestions based on partial query
// Used for auto-complete functionality
func (r *SearchRepository) GetSuggestions(ctx context.Context, query string, limit int) ([]string, error) {
	if query == "" {
		return nil, nil
	}

	if limit <= 0 {
		limit = 10
	}
	if limit > 20 {
		limit = 20
	}

	// Get unique titles that match the query prefix
	// Using prefix search withILIKE for faster matching
	sqlQuery := `
		(
			SELECT DISTINCT title
			FROM incidents
			WHERE title ILIKE $1
			ORDER BY title
			LIMIT $2
		)
		UNION
		(
			SELECT DISTINCT title
			FROM skills
			WHERE title ILIKE $1
			ORDER BY title
			LIMIT $2
		)
		LIMIT $2
	`

	rows, err := r.db.QueryContext(ctx, sqlQuery, query+"%", limit)
	if err != nil {
		return nil, fmt.Errorf("suggestions query failed: %w", err)
	}
	defer rows.Close()

	suggestions := []string{}
	for rows.Next() {
		var title string
		if err := rows.Scan(&title); err != nil {
			return nil, err
		}
		suggestions = append(suggestions, title)
	}

	return suggestions, nil
}

// =============================================================================
// SEARCH STATISTICS
// =============================================================================

// SearchStats holds search-related statistics
type SearchStats struct {
	TotalIndexedIncidents int `json:"total_indexed_incidents"`
	TotalIndexedSkills    int `json:"total_indexed_skills"`
}

// GetSearchStats returns statistics about indexed content
func (r *SearchRepository) GetSearchStats(ctx context.Context) (*SearchStats, error) {
	stats := &SearchStats{}

	// Count incidents with search_vector
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM incidents WHERE search_vector IS NOT NULL
	`).Scan(&stats.TotalIndexedIncidents)
	if err != nil {
		return nil, fmt.Errorf("failed to get incident stats: %w", err)
	}

	// Count skills with search_vector
	err = r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM skills WHERE search_vector IS NOT NULL
	`).Scan(&stats.TotalIndexedSkills)
	if err != nil {
		return nil, fmt.Errorf("failed to get skill stats: %w", err)
	}

	return stats, nil
}

// =============================================================================
// SEARCH HEALTH CHECK
// =============================================================================

// CheckSearchHealth verifies that search indexes are properly configured
func (r *SearchRepository) CheckSearchHealth(ctx context.Context) error {
	// Check that search_vector columns exist
	var count int

	// Check incidents search_vector
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM information_schema.columns 
		WHERE table_name = 'incidents' AND column_name = 'search_vector'
	`).Scan(&count)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	if count == 0 {
		return fmt.Errorf("incidents.search_vector column not found")
	}

	// Check skills search_vector
	err = r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM information_schema.columns 
		WHERE table_name = 'skills' AND column_name = 'search_vector'
	`).Scan(&count)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	if count == 0 {
		return fmt.Errorf("skills.search_vector column not found")
	}

	// Check GIN indexes exist
	err = r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM pg_indexes 
		WHERE tablename IN ('incidents', 'skills') 
		  AND indexname IN ('idx_incidents_search_vector', 'idx_skills_search_vector')
		  AND indexdef LIKE '%gin%'
	`).Scan(&count)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	if count < 2 {
		return fmt.Errorf("GIN indexes not found for search_vector columns")
	}

	return nil
}

// =============================================================================
// INCIDENT REPOSITORY FULL-TEXT METHODS
// =============================================================================

// IncidentRepository extends with full-text search methods
// This is added here for convenience - search methods are on SearchRepository

// GetIncidentSuggestions returns title suggestions for incidents (for auto-complete)
func (r *SearchRepository) GetIncidentSuggestions(ctx context.Context, query string, limit int) ([]string, error) {
	if query == "" {
		return nil, nil
	}

	if limit <= 0 {
		limit = 10
	}
	if limit > 20 {
		limit = 20
	}

	sqlQuery := `
		SELECT title
		FROM incidents
		WHERE title ILIKE $1
		ORDER BY created_at DESC
		LIMIT $2
	`

	rows, err := r.db.QueryContext(ctx, sqlQuery, query+"%", limit)
	if err != nil {
		return nil, fmt.Errorf("incident suggestions failed: %w", err)
	}
	defer rows.Close()

	suggestions := []string{}
	for rows.Next() {
		var title string
		if err := rows.Scan(&title); err != nil {
			return nil, err
		}
		suggestions = append(suggestions, title)
	}

	return suggestions, nil
}

// UUIDFromString converts a string to uuid.UUID, returning nil on error
func UUIDFromString(s string) (*uuid.UUID, error) {
	if s == "" {
		return nil, nil
	}
	id, err := uuid.Parse(s)
	if err != nil {
		return nil, err
	}
	return &id, nil
}
