package services

import (
	"errors"
	"fmt"

	"incident-dashboard/internal/models"
	"incident-dashboard/internal/repositories"

	"github.com/google/uuid"
)

// IncidentService handles business logic for incidents
type IncidentService struct {
	repo *repositories.IncidentRepository
}

// NewIncidentService creates a new IncidentService
func NewIncidentService(repo *repositories.IncidentRepository) *IncidentService {
	return &IncidentService{repo: repo}
}

// List retrieves incidents with pagination and filtering
func (s *IncidentService) List(page, pageSize int, filters map[string]interface{}) (*models.IncidentListResponse, error) {
	return s.repo.List(page, pageSize, filters)
}

// GetByID retrieves an incident by ID
func (s *IncidentService) GetByID(id string) (*models.Incident, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("invalid incident ID format: %w", err)
	}

	incident, err := s.repo.GetByID(uid)
	if err != nil {
		return nil, err
	}

	return incident, nil
}

// Create creates a new incident
func (s *IncidentService) Create(req *models.CreateIncidentRequest, createdBy string) (*models.Incident, error) {
	// Validate request
	if err := req.Validate(); err != nil {
		return nil, err
	}

	userID, err := uuid.Parse(createdBy)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID format: %w", err)
	}

	return s.repo.Create(req, userID)
}

// Update updates an existing incident
func (s *IncidentService) Update(id string, req *models.UpdateIncidentRequest) (*models.Incident, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("invalid incident ID format: %w", err)
	}

	// Validate status if provided
	if req.Status != nil {
		if !isValidStatus(*req.Status) {
			return nil, errors.New("invalid status, must be one of: open, investigating, resolved")
		}
	}

	// Validate priority if provided
	if req.Priority != nil {
		if !isValidPriority(*req.Priority) {
			return nil, errors.New("invalid priority, must be one of: urgent, normal")
		}
	}

	// Validate severity if provided
	if req.Severity != nil {
		if !isValidSeverity(*req.Severity) {
			return nil, errors.New("invalid severity, must be one of: critical, high, medium, low")
		}
	}

	// Validate title if provided
	if req.Title != nil && *req.Title == "" {
		return nil, errors.New("title cannot be empty")
	}

	// Validate description if provided
	if req.Description != nil && *req.Description == "" {
		return nil, errors.New("description cannot be empty")
	}

	return s.repo.Update(uid, req)
}

// Delete deletes an incident
func (s *IncidentService) Delete(id string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return fmt.Errorf("invalid incident ID format: %w", err)
	}

	return s.repo.Delete(uid)
}

// LinkSkill links a skill to an incident
func (s *IncidentService) LinkSkill(incidentID, skillID string) error {
	incidentUUID, err := uuid.Parse(incidentID)
	if err != nil {
		return fmt.Errorf("invalid incident ID: %w", err)
	}

	skillUUID, err := uuid.Parse(skillID)
	if err != nil {
		return fmt.Errorf("invalid skill ID: %w", err)
	}

	// Verify incident exists
	_, err = s.repo.GetByID(incidentUUID)
	if err != nil {
		return fmt.Errorf("incident not found: %w", err)
	}

	return s.repo.LinkSkill(incidentUUID, skillUUID)
}

// UnlinkSkill removes a skill link from an incident
func (s *IncidentService) UnlinkSkill(incidentID, skillID string) error {
	incidentUUID, err := uuid.Parse(incidentID)
	if err != nil {
		return fmt.Errorf("invalid incident ID: %w", err)
	}

	skillUUID, err := uuid.Parse(skillID)
	if err != nil {
		return fmt.Errorf("invalid skill ID: %w", err)
	}

	return s.repo.UnlinkSkill(incidentUUID, skillUUID)
}

// GetLinkedSkills retrieves all linked skill IDs for an incident
func (s *IncidentService) GetLinkedSkills(id string) ([]string, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("invalid incident ID format: %w", err)
	}

	uids, err := s.repo.GetLinkedSkills(uid)
	if err != nil {
		return nil, err
	}

	// Convert []uuid.UUID to []string
	result := make([]string, len(uids))
	for i, u := range uids {
		result[i] = u.String()
	}
	return result, nil
}

// isValidStatus checks if the status value is valid
func isValidStatus(status string) bool {
	validStatuses := map[string]bool{
		"open":          true,
		"investigating": true,
		"resolved":      true,
	}
	return validStatuses[status]
}

// isValidPriority checks if the priority value is valid
func isValidPriority(priority string) bool {
	validPriorities := map[string]bool{
		"urgent": true,
		"normal": true,
	}
	return validPriorities[priority]
}

// isValidSeverity checks if the severity value is valid
func isValidSeverity(severity string) bool {
	validSeverities := map[string]bool{
		"critical": true,
		"high":     true,
		"medium":   true,
		"low":      true,
	}
	return validSeverities[severity]
}
