package services

import (
	"context"
	"fmt"
	"strings"

	"incident-dashboard/internal/models"
	"incident-dashboard/internal/repositories"

	"github.com/google/uuid"
)

// SkillService handles business logic for skills
type SkillService struct {
	skillRepo   *repositories.SkillRepository
	incidentRepo *repositories.IncidentRepository
	embeddingSvc *EmbeddingService
}

// NewSkillService creates a new SkillService
func NewSkillService(
	skillRepo *repositories.SkillRepository,
	incidentRepo *repositories.IncidentRepository,
	embeddingSvc *EmbeddingService,
) *SkillService {
	return &SkillService{
		skillRepo:    skillRepo,
		incidentRepo: incidentRepo,
		embeddingSvc: embeddingSvc,
	}
}

// SkillServiceInterface defines the contract for skill service operations
type SkillServiceInterface interface {
	List(ctx context.Context, page, pageSize int, filters map[string]interface{}) (*models.SkillListResponse, error)
	GetByID(ctx context.Context, id string) (*models.Skill, error)
	Create(ctx context.Context, req *models.CreateSkillRequest, authorID string) (*models.Skill, error)
	Update(ctx context.Context, id string, req *models.UpdateSkillRequest) (*models.Skill, error)
	Delete(ctx context.Context, id string) error
	LinkToIncident(ctx context.Context, incidentID, skillID string) error
	UnlinkFromIncident(ctx context.Context, incidentID, skillID string) error
	GetLinkedIncidents(ctx context.Context, skillID string) ([]models.Incident, error)
	CreateFromIncident(ctx context.Context, incidentID string, authorID string) (*models.Skill, error)
	LinkSkillToIncident(ctx context.Context, incidentID, skillID string) error
	UnlinkSkillFromIncident(ctx context.Context, incidentID, skillID string) error
}

// List retrieves skills with pagination and filtering
func (s *SkillService) List(ctx context.Context, page, pageSize int, filters map[string]interface{}) (*models.SkillListResponse, error) {
	return s.skillRepo.List(ctx, page, pageSize, filters)
}

// GetByID retrieves a skill by ID
func (s *SkillService) GetByID(ctx context.Context, id string) (*models.Skill, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("invalid skill ID format: %w", err)
	}

	skill, err := s.skillRepo.GetByID(ctx, uid)
	if err != nil {
		return nil, err
	}

	return skill, nil
}

// Create creates a new skill
func (s *SkillService) Create(ctx context.Context, req *models.CreateSkillRequest, authorID string) (*models.Skill, error) {
	// Validate request (BR-006: Skill titles must be unique)
	if err := req.Validate(); err != nil {
		return nil, err
	}

	// Check for duplicate title
	exists, err := s.skillRepo.TitleExists(ctx, req.Title, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to check title uniqueness: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("skill with title '%s' already exists", req.Title)
	}

	// Parse author ID
	userID, err := uuid.Parse(authorID)
	if err != nil {
		return nil, fmt.Errorf("invalid author ID format: %w", err)
	}

	// Create the skill
	skill, err := s.skillRepo.Create(ctx, req, userID)
	if err != nil {
		return nil, err
	}

	// Generate embedding for semantic search (non-blocking on failure)
	go s.generateEmbeddingAsync(skill)

	return skill, nil
}

// Update updates an existing skill
func (s *SkillService) Update(ctx context.Context, id string, req *models.UpdateSkillRequest) (*models.Skill, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("invalid skill ID format: %w", err)
	}

	// Validate title if provided
	if req.Title != nil {
		if len(*req.Title) < 3 {
			return nil, fmt.Errorf("title must be at least 3 characters")
		}
		if len(*req.Title) > 255 {
			return nil, fmt.Errorf("title must be at most 255 characters")
		}
		if *req.Title == "" {
			return nil, fmt.Errorf("title cannot be empty")
		}

		// Check for duplicate title (excluding current skill)
		excludeID := uid
		exists, err := s.skillRepo.TitleExists(ctx, *req.Title, &excludeID)
		if err != nil {
			return nil, fmt.Errorf("failed to check title uniqueness: %w", err)
		}
		if exists {
			return nil, fmt.Errorf("skill with title '%s' already exists", *req.Title)
		}
	}

	// Validate content if provided
	if req.Content != nil {
		if len(*req.Content) < 10 {
			return nil, fmt.Errorf("content must be at least 10 characters")
		}
	}

	// Update the skill
	skill, err := s.skillRepo.Update(ctx, uid, req)
	if err != nil {
		return nil, err
	}

	// Regenerate embedding for semantic search (non-blocking on failure)
	go s.generateEmbeddingAsync(skill)

	return skill, nil
}

// Delete deletes a skill
func (s *SkillService) Delete(ctx context.Context, id string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return fmt.Errorf("invalid skill ID format: %w", err)
	}

	return s.skillRepo.Delete(ctx, uid)
}

// LinkToIncident links a skill to an incident
func (s *SkillService) LinkToIncident(ctx context.Context, incidentID, skillID string) error {
	// Parse IDs
	incidentUID, err := uuid.Parse(incidentID)
	if err != nil {
		return fmt.Errorf("invalid incident ID format: %w", err)
	}

	skillUID, err := uuid.Parse(skillID)
	if err != nil {
		return fmt.Errorf("invalid skill ID format: %w", err)
	}

	// Verify incident exists
	_, err = s.incidentRepo.GetByID(incidentUID)
	if err != nil {
		return fmt.Errorf("incident not found: %w", err)
	}

	// Verify skill exists
	exists, err := s.skillRepo.SkillExists(ctx, skillUID)
	if err != nil {
		return fmt.Errorf("failed to check skill: %w", err)
	}
	if !exists {
		return fmt.Errorf("skill not found")
	}

	// Create link (handles BR-005 duplicate check)
	return s.skillRepo.LinkToIncident(ctx, incidentUID, skillUID)
}

// UnlinkFromIncident removes a link between a skill and an incident
func (s *SkillService) UnlinkFromIncident(ctx context.Context, incidentID, skillID string) error {
	// Parse IDs
	incidentUID, err := uuid.Parse(incidentID)
	if err != nil {
		return fmt.Errorf("invalid incident ID format: %w", err)
	}

	skillUID, err := uuid.Parse(skillID)
	if err != nil {
		return fmt.Errorf("invalid skill ID format: %w", err)
	}

	return s.skillRepo.UnlinkFromIncident(ctx, incidentUID, skillUID)
}

// GetLinkedIncidents retrieves all incidents linked to a skill
func (s *SkillService) GetLinkedIncidents(ctx context.Context, skillID string) ([]models.Incident, error) {
	uid, err := uuid.Parse(skillID)
	if err != nil {
		return nil, fmt.Errorf("invalid skill ID format: %w", err)
	}

	return s.skillRepo.GetLinkedIncidents(ctx, uid)
}

// CreateFromIncident creates a skill from a resolved incident
// Takes a resolved incident and creates a skill with:
// - Title: Based on incident title/service
// - Content: Resolution text + key learnings
// - Category: From incident service
// - Tags: From incident tags
func (s *SkillService) CreateFromIncident(ctx context.Context, incidentID string, authorID string) (*models.Skill, error) {
	// Parse IDs
	incidentUID, err := uuid.Parse(incidentID)
	if err != nil {
		return nil, fmt.Errorf("invalid incident ID format: %w", err)
	}

	userID, err := uuid.Parse(authorID)
	if err != nil {
		return nil, fmt.Errorf("invalid author ID format: %w", err)
	}

	// Get the incident
	incident, err := s.incidentRepo.GetByID(incidentUID)
	if err != nil {
		return nil, fmt.Errorf("incident not found: %w", err)
	}

	// Check if incident is resolved (BR-004 suggests this is for resolved incidents)
	// We'll allow creating from any incident but provide guidance
	resolutionText := ""
	if incident.Resolution != nil && *incident.Resolution != "" {
		resolutionText = *incident.Resolution
	}

	// Build skill content from incident
	var content strings.Builder
	content.WriteString("## Problem Summary\n")
	content.WriteString(incident.Title)
	if incident.Description != "" {
		content.WriteString("\n\n")
		content.WriteString(incident.Description)
	}

	if resolutionText != "" {
		content.WriteString("\n\n## Resolution\n")
		content.WriteString(resolutionText)
	}

	// Add learnings section
	content.WriteString("\n\n## Key Learnings\n")
	content.WriteString("- Issue identification: ")
	if incident.AffectedService != "" {
		content.WriteString(incident.AffectedService)
	} else {
		content.WriteString("Service affected")
	}
	content.WriteString("\n- Root cause analysis pending")

	// Build skill title
	var title strings.Builder
	title.WriteString(incident.Title)
	if incident.AffectedService != "" {
		title.WriteString(" - ")
		title.WriteString(incident.AffectedService)
	}

	// Truncate title if too long (max 255 chars)
	titleStr := title.String()
	if len(titleStr) > 200 {
		titleStr = titleStr[:197] + "..."
	}

	// Build category from service
	category := ""
	if incident.AffectedService != "" {
		category = incident.AffectedService
	}

	// Build tags from incident tags plus additional metadata
	tags := make([]string, 0, len(incident.Tags)+3)
	tags = append(tags, incident.Tags...)
	if incident.Status == "resolved" {
		tags = append(tags, "resolved")
	}
	if incident.Priority == "urgent" {
		tags = append(tags, "high-priority")
	}
	// Add severity as tag
	tags = append(tags, incident.Severity)

	// Remove duplicates
	tags = uniqueTags(tags)

	// Check for duplicate title
	exists, err := s.skillRepo.TitleExists(ctx, titleStr, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to check title uniqueness: %w", err)
	}
	if exists {
		// Add suffix to make unique
		titleStr = fmt.Sprintf("%s (Incident #%s)", titleStr[:min(len(titleStr), 180)], incidentID[:8])
	}

	// Create the skill request
	req := &models.CreateSkillRequest{
		Title:    titleStr,
		Content:  content.String(),
		Category: category,
		Tags:     tags,
	}

	// Create the skill
	skill, err := s.skillRepo.Create(ctx, req, userID)
	if err != nil {
		return nil, err
	}

	// Auto-link the skill to the incident (if skill has sufficient content per BR-004)
	if resolutionText != "" && len(resolutionText) >= 50 {
		skillUUID, _ := uuid.Parse(skill.ID)
		if linkErr := s.skillRepo.LinkToIncident(ctx, incidentUID, skillUUID); linkErr != nil {
			// Non-fatal: skill created successfully, just not linked
			// Log this if we had logging
		}
	}

	// Generate embedding for semantic search
	go s.generateEmbeddingAsync(skill)

	return skill, nil
}

// LinkSkillToIncident links a skill to an incident (for incident handler)
func (s *SkillService) LinkSkillToIncident(ctx context.Context, incidentID, skillID string) error {
	// Parse IDs
	incidentUID, err := uuid.Parse(incidentID)
	if err != nil {
		return fmt.Errorf("invalid incident ID format: %w", err)
	}

	skillUID, err := uuid.Parse(skillID)
	if err != nil {
		return fmt.Errorf("invalid skill ID format: %w", err)
	}

	// Verify skill exists
	exists, err := s.skillRepo.SkillExists(ctx, skillUID)
	if err != nil {
		return fmt.Errorf("failed to check skill: %w", err)
	}
	if !exists {
		return fmt.Errorf("skill not found")
	}

	return s.skillRepo.LinkToIncident(ctx, incidentUID, skillUID)
}

// UnlinkSkillFromIncident removes a skill link from an incident (for incident handler)
func (s *SkillService) UnlinkSkillFromIncident(ctx context.Context, incidentID, skillID string) error {
	// Parse IDs
	incidentUID, err := uuid.Parse(incidentID)
	if err != nil {
		return fmt.Errorf("invalid incident ID format: %w", err)
	}

	skillUID, err := uuid.Parse(skillID)
	if err != nil {
		return fmt.Errorf("invalid skill ID format: %w", err)
	}

	return s.skillRepo.UnlinkFromIncident(ctx, incidentUID, skillUID)
}

// generateEmbeddingAsync generates embedding for a skill in a goroutine
func (s *SkillService) generateEmbeddingAsync(skill *models.Skill) {
	if s.embeddingSvc == nil {
		return
	}

	ctx := context.Background()
	text := fmt.Sprintf("%s\n%s\n%s", skill.Title, skill.Content, skill.Category)
	if len(skill.Tags) > 0 {
		text += "\n" + strings.Join(skill.Tags, ", ")
	}

	result, err := s.embeddingSvc.GenerateEmbedding(ctx, text)
	if err != nil {
		// Log error but don't fail the operation
		// In production, use proper logging
		return
	}

	// Store embedding in Qdrant or update in database
	// For now, this is a placeholder - in production, you'd store the vector
	// in a vector database (Qdrant, Pinecone, etc.)
	_ = result
}

// uniqueTags removes duplicate tags
func uniqueTags(tags []string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0, len(tags))
	for _, tag := range tags {
		normalized := strings.ToLower(strings.TrimSpace(tag))
		if normalized != "" && !seen[normalized] {
			seen[normalized] = true
			result = append(result, normalized)
		}
	}
	return result
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}