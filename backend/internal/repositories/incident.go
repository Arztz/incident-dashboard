package repositories

import (
	"database/sql"
	"fmt"
	"strings"

	"incident-dashboard/internal/models"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// IncidentRepository handles database operations for incidents
type IncidentRepository struct {
	db *sql.DB
}

// NewIncidentRepository creates a new IncidentRepository
func NewIncidentRepository(db *sql.DB) *IncidentRepository {
	return &IncidentRepository{db: db}
}

// IncidentRepoInterface defines the contract for incident repository operations
type IncidentRepoInterface interface {
	InitSchema() error
	List(page, pageSize int, filters map[string]interface{}) (*models.IncidentListResponse, error)
	GetByID(id uuid.UUID) (*models.Incident, error)
	Create(req *models.CreateIncidentRequest, userID uuid.UUID) (*models.Incident, error)
	Update(id uuid.UUID, req *models.UpdateIncidentRequest) (*models.Incident, error)
	Delete(id uuid.UUID) error
	LinkSkill(incidentID, skillID uuid.UUID) error
	UnlinkSkill(incidentID, skillID uuid.UUID) error
	GetLinkedSkills(incidentID uuid.UUID) ([]uuid.UUID, error)
}

// InitSchema creates the incidents and incident_skills tables
func (r *IncidentRepository) InitSchema() error {
	queries := []string{
		// Main incidents table
		`CREATE TABLE IF NOT EXISTS incidents (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			title VARCHAR(500) NOT NULL,
			description TEXT,
			status VARCHAR(50) NOT NULL DEFAULT 'open',
			priority VARCHAR(50) NOT NULL DEFAULT 'normal',
			severity VARCHAR(50) NOT NULL DEFAULT 'medium',
			affected_service VARCHAR(255),
			tags TEXT[],
			resolution TEXT,
			created_by UUID NOT NULL REFERENCES users(id),
			assigned_to UUID REFERENCES users(id),
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			resolved_at TIMESTAMP WITH TIME ZONE
		)`,

		// Incident skills junction table
		`CREATE TABLE IF NOT EXISTS incident_skills (
			incident_id UUID NOT NULL REFERENCES incidents(id) ON DELETE CASCADE,
			skill_id UUID NOT NULL REFERENCES skills(id) ON DELETE CASCADE,
			added_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			PRIMARY KEY (incident_id, skill_id)
		)`,

		// Indexes for common queries
		`CREATE INDEX IF NOT EXISTS idx_incidents_status ON incidents(status)`,
		`CREATE INDEX IF NOT EXISTS idx_incidents_priority ON incidents(priority)`,
		`CREATE INDEX IF NOT EXISTS idx_incidents_severity ON incidents(severity)`,
		`CREATE INDEX IF NOT EXISTS idx_incidents_created_by ON incidents(created_by)`,
		`CREATE INDEX IF NOT EXISTS idx_incidents_assigned_to ON incidents(assigned_to)`,
		`CREATE INDEX IF NOT EXISTS idx_incidents_created_at ON incidents(created_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_incidents_affected_service ON incidents(affected_service)`,
		`CREATE INDEX IF NOT EXISTS idx_incident_skills_incident_id ON incident_skills(incident_id)`,
		`CREATE INDEX IF NOT EXISTS idx_incident_skills_skill_id ON incident_skills(skill_id)`,
	}

	for _, query := range queries {
		if _, err := r.db.Exec(query); err != nil {
			return fmt.Errorf("failed to execute schema: %w", err)
		}
	}

	return nil
}

// List retrieves incidents with pagination and filtering
func (r *IncidentRepository) List(page, pageSize int, filters map[string]interface{}) (*models.IncidentListResponse, error) {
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

	if status, ok := filters["status"]; ok {
		whereConditions = append(whereConditions, fmt.Sprintf("i.status = $%d", argIndex))
		args = append(args, status)
		argIndex++
	}
	if priority, ok := filters["priority"]; ok {
		whereConditions = append(whereConditions, fmt.Sprintf("i.priority = $%d", argIndex))
		args = append(args, priority)
		argIndex++
	}
	if service, ok := filters["service"]; ok {
		whereConditions = append(whereConditions, fmt.Sprintf("i.affected_service ILIKE $%d", argIndex))
		args = append(args, "%"+service.(string)+"%")
		argIndex++
	}
	if severity, ok := filters["severity"]; ok {
		whereConditions = append(whereConditions, fmt.Sprintf("i.severity = $%d", argIndex))
		args = append(args, severity)
		argIndex++
	}

	whereClause := ""
	if len(whereConditions) > 0 {
		whereClause = "WHERE " + strings.Join(whereConditions, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM incidents i %s", whereClause)
	var total int
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, err
	}

	// Get incidents
	listQuery := fmt.Sprintf(`
		SELECT i.id, i.title, i.description, i.status, i.priority, i.severity,
		       i.affected_service, i.tags, i.resolution, i.created_by, i.assigned_to,
		       i.created_at, i.updated_at, i.resolved_at
		FROM incidents i
		%s
		ORDER BY i.created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, pageSize, offset)

	rows, err := r.db.Query(listQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	incidents := []models.Incident{}
	for rows.Next() {
		incident, err := scanIncidentRow(rows)
		if err != nil {
			return nil, err
		}
		incidents = append(incidents, *incident)
	}

	totalPages := (total + pageSize - 1) / pageSize

	return &models.IncidentListResponse{
		Incidents:  incidents,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// GetByID retrieves an incident by its ID
func (r *IncidentRepository) GetByID(id uuid.UUID) (*models.Incident, error) {
	query := `
		SELECT id, title, description, status, priority, severity,
		       affected_service, tags, resolution, created_by, assigned_to,
		       created_at, updated_at, resolved_at
		FROM incidents
		WHERE id = $1
	`

	var incident models.Incident
	var tags []string
	var resolutionStr sql.NullString
	var assignedTo sql.NullString
	var resolvedAt sql.NullTime

	err := r.db.QueryRow(query, id).Scan(
		&incident.ID,
		&incident.Title,
		&incident.Description,
		&incident.Status,
		&incident.Priority,
		&incident.Severity,
		&incident.AffectedService,
		pq.Array(&tags),
		&resolutionStr,
		&incident.CreatedBy,
		&assignedTo,
		&incident.CreatedAt,
		&incident.UpdatedAt,
		&resolvedAt,
	)

	if err == sql.ErrNoRows {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	incident.Tags = tags
	if resolutionStr.Valid {
		incident.Resolution = &resolutionStr.String
	}
	if assignedTo.Valid {
		uid, _ := uuid.Parse(assignedTo.String)
		incident.AssignedTo = &uid
	}
	if resolvedAt.Valid {
		incident.ResolvedAt = &resolvedAt.Time
	}

	return &incident, nil
}

// Create creates a new incident
func (r *IncidentRepository) Create(req *models.CreateIncidentRequest, userID uuid.UUID) (*models.Incident, error) {
	query := `
		INSERT INTO incidents (title, description, affected_service, tags, priority, severity, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, title, description, status, priority, severity, affected_service, tags,
		          resolution, created_by, assigned_to, created_at, updated_at, resolved_at
	`

	priority := req.Priority
	if priority == "" {
		priority = "normal"
	}

	severity := req.Severity
	if severity == "" {
		severity = "medium"
	}

	tags := req.Tags
	if tags == nil {
		tags = []string{}
	}

	incident := &models.Incident{}
	var resolutionStr sql.NullString
	var assignedTo sql.NullString
	var resolvedAt sql.NullTime

	err := r.db.QueryRow(query,
		req.Title,
		req.Description,
		req.AffectedService,
		pq.Array(tags),
		priority,
		severity,
		userID,
	).Scan(
		&incident.ID,
		&incident.Title,
		&incident.Description,
		&incident.Status,
		&incident.Priority,
		&incident.Severity,
		&incident.AffectedService,
		pq.Array(&incident.Tags),
		&resolutionStr,
		&incident.CreatedBy,
		&assignedTo,
		&incident.CreatedAt,
		&incident.UpdatedAt,
		&resolvedAt,
	)

	if err != nil {
		return nil, err
	}

	if resolutionStr.Valid {
		incident.Resolution = &resolutionStr.String
	}
	if assignedTo.Valid {
		uid, _ := uuid.Parse(assignedTo.String)
		incident.AssignedTo = &uid
	}

	return incident, nil
}

// Update updates an existing incident
func (r *IncidentRepository) Update(id uuid.UUID, req *models.UpdateIncidentRequest) (*models.Incident, error) {
	// First check if incident exists
	existing, err := r.GetByID(id)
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
	if req.Description != nil {
		setClauses = append(setClauses, fmt.Sprintf("description = $%d", argIndex))
		args = append(args, *req.Description)
		argIndex++
	}
	if req.Status != nil {
		setClauses = append(setClauses, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, *req.Status)
		argIndex++

		// Auto-set resolved_at when status becomes resolved
		if *req.Status == "resolved" && existing.Status != "resolved" {
			setClauses = append(setClauses, "resolved_at = NOW()")
		}
	}
	if req.Priority != nil {
		setClauses = append(setClauses, fmt.Sprintf("priority = $%d", argIndex))
		args = append(args, *req.Priority)
		argIndex++
	}
	if req.Severity != nil {
		setClauses = append(setClauses, fmt.Sprintf("severity = $%d", argIndex))
		args = append(args, *req.Severity)
		argIndex++
	}
	if req.AffectedService != nil {
		setClauses = append(setClauses, fmt.Sprintf("affected_service = $%d", argIndex))
		args = append(args, *req.AffectedService)
		argIndex++
	}
	if req.Tags != nil {
		setClauses = append(setClauses, fmt.Sprintf("tags = $%d", argIndex))
		args = append(args, pq.Array(*req.Tags))
		argIndex++
	}
	if req.Resolution != nil {
		setClauses = append(setClauses, fmt.Sprintf("resolution = $%d", argIndex))
		args = append(args, *req.Resolution)
		argIndex++
	}
	if req.AssignedTo != nil {
		setClauses = append(setClauses, fmt.Sprintf("assigned_to = $%d", argIndex))
		args = append(args, *req.AssignedTo)
		argIndex++
	}

	if len(setClauses) == 0 {
		return existing, nil
	}

	// Always update the updated_at timestamp
	setClauses = append(setClauses, "updated_at = NOW()")

	query := fmt.Sprintf(`
		UPDATE incidents
		SET %s
		WHERE id = $%d
		RETURNING id, title, description, status, priority, severity, affected_service, tags,
		          resolution, created_by, assigned_to, created_at, updated_at, resolved_at
	`, strings.Join(setClauses, ", "), argIndex)

	args = append(args, id)

	incident := &models.Incident{}
	var resolutionStr sql.NullString
	var assignedTo sql.NullString
	var resolvedAt sql.NullTime

	err = r.db.QueryRow(query, args...).Scan(
		&incident.ID,
		&incident.Title,
		&incident.Description,
		&incident.Status,
		&incident.Priority,
		&incident.Severity,
		&incident.AffectedService,
		pq.Array(&incident.Tags),
		&resolutionStr,
		&incident.CreatedBy,
		&assignedTo,
		&incident.CreatedAt,
		&incident.UpdatedAt,
		&resolvedAt,
	)

	if err == sql.ErrNoRows {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	if resolutionStr.Valid {
		incident.Resolution = &resolutionStr.String
	}
	if assignedTo.Valid {
		uid, _ := uuid.Parse(assignedTo.String)
		incident.AssignedTo = &uid
	}
	if resolvedAt.Valid {
		incident.ResolvedAt = &resolvedAt.Time
	}

	return incident, nil
}

// Delete deletes an incident by ID
func (r *IncidentRepository) Delete(id uuid.UUID) error {
	query := `DELETE FROM incidents WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return models.ErrNotFound
	}

	return nil
}

// LinkSkill creates a link between an incident and a skill
func (r *IncidentRepository) LinkSkill(incidentID, skillID uuid.UUID) error {
	// First verify incident exists
	if _, err := r.GetByID(incidentID); err != nil {
		return err
	}

	query := `INSERT INTO incident_skills (incident_id, skill_id) VALUES ($1, $2)`
	_, err := r.db.Exec(query, incidentID, skillID)

	if pqErr, ok := err.(*pq.Error); ok {
		if pqErr.Code == "23505" { // unique_violation
			return models.ErrConflict
		}
	}
	return err
}

// UnlinkSkill removes a link between an incident and a skill
func (r *IncidentRepository) UnlinkSkill(incidentID, skillID uuid.UUID) error {
	query := `DELETE FROM incident_skills WHERE incident_id = $1 AND skill_id = $2`
	_, err := r.db.Exec(query, incidentID, skillID)
	return err
}

// GetLinkedSkills retrieves all skill IDs linked to an incident
func (r *IncidentRepository) GetLinkedSkills(incidentID uuid.UUID) ([]uuid.UUID, error) {
	// First verify incident exists
	if _, err := r.GetByID(incidentID); err != nil {
		return nil, err
	}

	query := `SELECT skill_id FROM incident_skills WHERE incident_id = $1`
	rows, err := r.db.Query(query, incidentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var skillIDs []uuid.UUID
	for rows.Next() {
		var skillID uuid.UUID
		if err := rows.Scan(&skillID); err != nil {
			return nil, err
		}
		skillIDs = append(skillIDs, skillID)
	}

	return skillIDs, nil
}

// scanIncidentRow scans a database row into an Incident struct
func scanIncidentRow(rows *sql.Rows) (*models.Incident, error) {
	incident := &models.Incident{}
	var tags []string
	var resolutionStr sql.NullString
	var assignedTo sql.NullString
	var resolvedAt sql.NullTime

	err := rows.Scan(
		&incident.ID,
		&incident.Title,
		&incident.Description,
		&incident.Status,
		&incident.Priority,
		&incident.Severity,
		&incident.AffectedService,
		pq.Array(&tags),
		&resolutionStr,
		&incident.CreatedBy,
		&assignedTo,
		&incident.CreatedAt,
		&incident.UpdatedAt,
		&resolvedAt,
	)

	if err != nil {
		return nil, err
	}

	incident.Tags = tags
	if resolutionStr.Valid {
		incident.Resolution = &resolutionStr.String
	}
	if assignedTo.Valid {
		uid, _ := uuid.Parse(assignedTo.String)
		incident.AssignedTo = &uid
	}
	if resolvedAt.Valid {
		incident.ResolvedAt = &resolvedAt.Time
	}

	return incident, nil
}