package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"incident-dashboard/internal/models"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// SkillRepository handles database operations for skills
type SkillRepository struct {
	db *sql.DB
}

// NewSkillRepository creates a new SkillRepository
func NewSkillRepository(db *sql.DB) *SkillRepository {
	return &SkillRepository{db: db}
}

// SkillRepoInterface defines the contract for skill repository operations
type SkillRepoInterface interface {
	InitSchema() error
	List(ctx context.Context, page, pageSize int, filters map[string]interface{}) (*models.SkillListResponse, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.Skill, error)
	Create(ctx context.Context, req *models.CreateSkillRequest, authorID uuid.UUID) (*models.Skill, error)
	Update(ctx context.Context, id uuid.UUID, req *models.UpdateSkillRequest) (*models.Skill, error)
	Delete(ctx context.Context, id uuid.UUID) error
	TitleExists(ctx context.Context, title string, excludeID *uuid.UUID) (bool, error)
	LinkToIncident(ctx context.Context, incidentID, skillID uuid.UUID) error
	UnlinkFromIncident(ctx context.Context, incidentID, skillID uuid.UUID) error
	GetLinkedIncidents(ctx context.Context, skillID uuid.UUID) ([]models.Incident, error)
	LinkExists(ctx context.Context, incidentID, skillID uuid.UUID) (bool, error)
	SkillExists(ctx context.Context, id uuid.UUID) (bool, error)
}

// InitSchema creates the skills table and indexes
func (r *SkillRepository) InitSchema() error {
	queries := []string{
		// Skills table with full-text search vector
		`CREATE TABLE IF NOT EXISTS skills (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			title VARCHAR(255) NOT NULL UNIQUE,
			content TEXT NOT NULL,
			category VARCHAR(100),
			tags TEXT[],
			author_id UUID REFERENCES users(id),
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			search_vector TSVECTOR
		)`,

		// GIN index for full-text search
		`CREATE INDEX IF NOT EXISTS idx_skills_search_vector ON skills USING GIN(search_vector)`,

		// GIN index for tag-based filtering
		`CREATE INDEX IF NOT EXISTS idx_skills_tags ON skills USING GIN(tags)`,

		// Index for category queries
		`CREATE INDEX IF NOT EXISTS idx_skills_category ON skills(category)`,

		// Index for title (for uniqueness checks)
		`CREATE INDEX IF NOT EXISTS idx_skills_title ON skills(title)`,

		// Index for sorting by creation date
		`CREATE INDEX IF NOT EXISTS idx_skills_created_at ON skills(created_at DESC)`,

		// Trigger to auto-update search_vector and updated_at
		`CREATE OR REPLACE FUNCTION update_skills_search_vector()
		RETURNS TRIGGER AS $$
		BEGIN
			NEW.search_vector := 
				setweight(to_tsvector('english', COALESCE(NEW.title, '')), 'A') ||
				setweight(to_tsvector('english', COALESCE(NEW.content, '')), 'B') ||
				setweight(to_tsvector('english', COALESCE(NEW.category, '')), 'C') ||
				setweight(to_tsvector('english', COALESCE(array_to_string(NEW.tags, ' '), '')), 'D');
			NEW.updated_at := NOW();
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql`,

		// Trigger to call the function on insert/update
		`DROP TRIGGER IF EXISTS skills_search_vector_trigger ON skills`,
		`CREATE TRIGGER skills_search_vector_trigger
		BEFORE INSERT OR UPDATE OF title, content, category, tags ON skills
		FOR EACH ROW EXECUTE FUNCTION update_skills_search_vector()`,
	}

	for _, query := range queries {
		if _, err := r.db.Exec(query); err != nil {
			return fmt.Errorf("failed to execute schema: %w", err)
		}
	}

	return nil
}

// List retrieves skills with pagination and filtering
func (r *SkillRepository) List(ctx context.Context, page, pageSize int, filters map[string]interface{}) (*models.SkillListResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	offset := (page - 1) * pageSize

	// Build WHERE clause
	whereConditions := []string{}
	args := []interface{}{}
	argIndex := 1

	if category, ok := filters["category"]; ok && category != "" {
		whereConditions = append(whereConditions, fmt.Sprintf("category = $%d", argIndex))
		args = append(args, category)
		argIndex++
	}

	if query, ok := filters["query"]; ok && query != "" {
		whereConditions = append(whereConditions, fmt.Sprintf("search_vector @@ plainto_tsquery('english', $%d)", argIndex))
		args = append(args, query)
		argIndex++
	}

	// Tag filtering using array overlap
	if tags, ok := filters["tags"]; ok {
		if tagSlice, ok := tags.([]string); ok && len(tagSlice) > 0 {
			whereConditions = append(whereConditions, fmt.Sprintf("tags && $%d", argIndex))
			args = append(args, pq.Array(tagSlice))
			argIndex++
		}
	}

	// Tags contains all of the specified tags
	if tagsAll, ok := filters["tags_all"]; ok {
		if tagSlice, ok := tagsAll.([]string); ok && len(tagSlice) > 0 {
			whereConditions = append(whereConditions, fmt.Sprintf("tags @> $%d", argIndex))
			args = append(args, pq.Array(tagSlice))
			argIndex++
		}
	}

	whereClause := ""
	if len(whereConditions) > 0 {
		whereClause = "WHERE " + strings.Join(whereConditions, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM skills %s", whereClause)
	var total int
	err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("count query failed: %w", err)
	}

	// Get skills
	listQuery := fmt.Sprintf(`
		SELECT id, title, content, category, tags, author_id, created_at, updated_at
		FROM skills
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, pageSize, offset)

	rows, err := r.db.QueryContext(ctx, listQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("list query failed: %w", err)
	}
	defer rows.Close()

	skills := []models.Skill{}
	for rows.Next() {
		skill, err := scanSkillRow(rows)
		if err != nil {
			return nil, fmt.Errorf("scan failed: %w", err)
		}
		skills = append(skills, *skill)
	}

	totalPages := 0
	if total > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}

	return &models.SkillListResponse{
		Skills:     skills,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// GetByID retrieves a skill by its ID
func (r *SkillRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Skill, error) {
	query := `
		SELECT id, title, content, category, tags, author_id, created_at, updated_at
		FROM skills
		WHERE id = $1
	`

	var skill models.Skill
	var category sql.NullString
	var authorID sql.NullString
	var tags []string

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&skill.ID,
		&skill.Title,
		&skill.Content,
		&category,
		pq.Array(&tags),
		&authorID,
		&skill.CreatedAt,
		&skill.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}

	skill.Tags = tags
	if category.Valid {
		skill.Category = category.String
	}
	if authorID.Valid {
		skill.Author = authorID.String
	}

	return &skill, nil
}

// Create creates a new skill
func (r *SkillRepository) Create(ctx context.Context, req *models.CreateSkillRequest, authorID uuid.UUID) (*models.Skill, error) {
	query := `
		INSERT INTO skills (title, content, category, tags, author_id)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, title, content, category, tags, author_id, created_at, updated_at
	`

	category := sql.NullString{String: req.Category, Valid: req.Category != ""}
	tags := req.Tags
	if tags == nil {
		tags = []string{}
	}

	skill := &models.Skill{}
	var authorIDStr sql.NullString
	var categoryStr sql.NullString
	var tagsOut []string

	err := r.db.QueryRowContext(ctx, query,
		req.Title,
		req.Content,
		category,
		pq.Array(tags),
		authorID,
	).Scan(
		&skill.ID,
		&skill.Title,
		&skill.Content,
		&categoryStr,
		pq.Array(&tagsOut),
		&authorIDStr,
		&skill.CreatedAt,
		&skill.UpdatedAt,
	)

	if pqErr, ok := err.(*pq.Error); ok {
		if pqErr.Code == "23505" { // unique_violation
			return nil, fmt.Errorf("skill with title '%s' already exists", req.Title)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("create failed: %w", err)
	}

	skill.Tags = tagsOut
	if categoryStr.Valid {
		skill.Category = categoryStr.String
	}
	if authorIDStr.Valid {
		skill.Author = authorIDStr.String
	}

	return skill, nil
}

// Update updates an existing skill
func (r *SkillRepository) Update(ctx context.Context, id uuid.UUID, req *models.UpdateSkillRequest) (*models.Skill, error) {
	// First check if skill exists
	_, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Build dynamic update query
	setClauses := []string{}
	args := []interface{}{}
	argIndex := 1

	if req.Title != nil {
		setClauses = append(setClauses, fmt.Sprintf("title = $%d", argIndex))
		args = append(args, *req.Title)
		argIndex++
	}
	if req.Content != nil {
		setClauses = append(setClauses, fmt.Sprintf("content = $%d", argIndex))
		args = append(args, *req.Content)
		argIndex++
	}
	if req.Category != nil {
		setClauses = append(setClauses, fmt.Sprintf("category = $%d", argIndex))
		category := ""
		if *req.Category != "" {
			category = *req.Category
		}
		args = append(args, category)
		argIndex++
	}
	if req.Tags != nil {
		setClauses = append(setClauses, fmt.Sprintf("tags = $%d", argIndex))
		args = append(args, pq.Array(*req.Tags))
		argIndex++
	}

	if len(setClauses) == 0 {
		// No updates, just return existing
		return r.GetByID(ctx, id)
	}

	query := fmt.Sprintf(`
		UPDATE skills
		SET %s
		WHERE id = $%d
		RETURNING id, title, content, category, tags, author_id, created_at, updated_at
	`, strings.Join(setClauses, ", "), argIndex)

	args = append(args, id)

	skill := &models.Skill{}
	var authorIDStr sql.NullString
	var categoryStr sql.NullString
	var tagsOut []string

	err = r.db.QueryRowContext(ctx, query, args...).Scan(
		&skill.ID,
		&skill.Title,
		&skill.Content,
		&categoryStr,
		pq.Array(&tagsOut),
		&authorIDStr,
		&skill.CreatedAt,
		&skill.UpdatedAt,
	)

	if pqErr, ok := err.(*pq.Error); ok {
		if pqErr.Code == "23505" { // unique_violation
			return nil, fmt.Errorf("skill with title already exists")
		}
	}
	if err != nil {
		return nil, fmt.Errorf("update failed: %w", err)
	}

	skill.Tags = tagsOut
	if categoryStr.Valid {
		skill.Category = categoryStr.String
	}
	if authorIDStr.Valid {
		skill.Author = authorIDStr.String
	}

	return skill, nil
}

// Delete deletes a skill by ID
func (r *SkillRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM skills WHERE id = $1`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected check failed: %w", err)
	}
	if rowsAffected == 0 {
		return models.ErrNotFound
	}

	return nil
}

// TitleExists checks if a skill with the given title exists
func (r *SkillRepository) TitleExists(ctx context.Context, title string, excludeID *uuid.UUID) (bool, error) {
	var query string
	var args []interface{}

	if excludeID != nil {
		query = `SELECT EXISTS(SELECT 1 FROM skills WHERE title = $1 AND id != $2)`
		args = []interface{}{title, *excludeID}
	} else {
		query = `SELECT EXISTS(SELECT 1 FROM skills WHERE title = $1)`
		args = []interface{}{title}
	}

	var exists bool
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("title exists check failed: %w", err)
	}

	return exists, nil
}

// LinkToIncident creates a link between a skill and an incident
func (r *SkillRepository) LinkToIncident(ctx context.Context, incidentID, skillID uuid.UUID) error {
	// Verify skill exists
	if exists, err := r.SkillExists(ctx, skillID); err != nil {
		return err
	} else if !exists {
		return models.ErrNotFound
	}

	query := `INSERT INTO incident_skills (incident_id, skill_id) VALUES ($1, $2)`
	_, err := r.db.ExecContext(ctx, query, incidentID, skillID)

	if pqErr, ok := err.(*pq.Error); ok {
		if pqErr.Code == "23505" { // unique_violation (BR-005)
			return models.ErrConflict
		}
	}
	if err != nil {
		return fmt.Errorf("link failed: %w", err)
	}

	return nil
}

// UnlinkFromIncident removes a link between a skill and an incident
func (r *SkillRepository) UnlinkFromIncident(ctx context.Context, incidentID, skillID uuid.UUID) error {
	query := `DELETE FROM incident_skills WHERE incident_id = $1 AND skill_id = $2`
	_, err := r.db.ExecContext(ctx, query, incidentID, skillID)
	if err != nil {
		return fmt.Errorf("unlink failed: %w", err)
	}
	return nil
}

// GetLinkedIncidents retrieves all incidents linked to a skill
func (r *SkillRepository) GetLinkedIncidents(ctx context.Context, skillID uuid.UUID) ([]models.Incident, error) {
	// First check if skill exists
	if exists, err := r.SkillExists(ctx, skillID); err != nil {
		return nil, err
	} else if !exists {
		return nil, models.ErrNotFound
	}

	query := `
		SELECT i.id, i.title, i.description, i.status, i.priority, i.severity,
		       i.affected_service, i.tags, i.resolution, i.created_by, i.assigned_to,
		       i.created_at, i.updated_at, i.resolved_at
		FROM incidents i
		INNER JOIN incident_skills iss ON i.id = iss.incident_id
		WHERE iss.skill_id = $1
		ORDER BY i.created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, skillID)
	if err != nil {
		return nil, fmt.Errorf("get linked incidents failed: %w", err)
	}
	defer rows.Close()

	incidents := []models.Incident{}
	for rows.Next() {
		incident, err := scanIncidentRow(rows)
		if err != nil {
			return nil, fmt.Errorf("scan failed: %w", err)
		}
		incidents = append(incidents, *incident)
	}

	return incidents, nil
}

// LinkExists checks if a link between incident and skill already exists
func (r *SkillRepository) LinkExists(ctx context.Context, incidentID, skillID uuid.UUID) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM incident_skills WHERE incident_id = $1 AND skill_id = $2)`
	var exists bool
	err := r.db.QueryRowContext(ctx, query, incidentID, skillID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("link exists check failed: %w", err)
	}
	return exists, nil
}

// SkillExists checks if a skill with the given ID exists
func (r *SkillRepository) SkillExists(ctx context.Context, id uuid.UUID) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM skills WHERE id = $1)`
	var exists bool
	err := r.db.QueryRowContext(ctx, query, id).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("skill exists check failed: %w", err)
	}
	return exists, nil
}

// scanSkillRow scans a database row into a Skill struct
func scanSkillRow(rows *sql.Rows) (*models.Skill, error) {
	skill := &models.Skill{}
	var category sql.NullString
	var authorID sql.NullString
	var tags []string

	err := rows.Scan(
		&skill.ID,
		&skill.Title,
		&skill.Content,
		&category,
		pq.Array(&tags),
		&authorID,
		&skill.CreatedAt,
		&skill.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	skill.Tags = tags
	if category.Valid {
		skill.Category = category.String
	}
	if authorID.Valid {
		skill.Author = authorID.String
	}

	return skill, nil
}