package models

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Incident status constants (per SRS Section 4, BR-001)
const (
	StatusOpen          = "open"
	StatusInvestigating = "investigating"
	StatusResolved      = "resolved"
	StatusClosed        = "closed"
)

// Incident priority constants
const (
	PriorityLow    = "low"
	PriorityNormal = "normal"
	PriorityHigh   = "high"
	PriorityUrgent = "urgent"
)

// Incident severity constants
const (
	SeverityLow      = "low"
	SeverityMedium   = "medium"
	SeverityHigh     = "high"
	SeverityCritical = "critical"
)

// Incident represents an incident in the system
type Incident struct {
	ID              uuid.UUID  `json:"id"`
	Title           string     `json:"title"`
	Description     string     `json:"description,omitempty"`
	Status          string     `json:"status"`
	Priority        string     `json:"priority"`
	Severity        string     `json:"severity,omitempty"`
	AffectedService string     `json:"affected_service,omitempty"`
	Tags            []string   `json:"tags,omitempty"`
	Resolution      *string    `json:"resolution,omitempty"`
	CreatedBy       uuid.UUID  `json:"created_by"`
	AssignedTo      *uuid.UUID `json:"assigned_to,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	ResolvedAt      *time.Time `json:"resolved_at,omitempty"`
}

// CreateIncidentRequest represents the request body for creating an incident
type CreateIncidentRequest struct {
	Title           string    `json:"title"`
	Description     string    `json:"description"`
	Status          string    `json:"status,omitempty"`
	Priority        string    `json:"priority,omitempty"`
	Severity        string    `json:"severity,omitempty"`
	AffectedService string    `json:"affected_service,omitempty"`
	Tags            []string  `json:"tags,omitempty"`
	Resolution      string    `json:"resolution,omitempty"`
	AssignedTo      *string   `json:"assigned_to,omitempty"`
	ResolvedAt      *time.Time `json:"resolved_at,omitempty"`
}

// UpdateIncidentRequest represents the request body for updating an incident
type UpdateIncidentRequest struct {
	Title           *string    `json:"title,omitempty"`
	Description     *string    `json:"description,omitempty"`
	Status          *string    `json:"status,omitempty"`
	Priority        *string    `json:"priority,omitempty"`
	Severity        *string    `json:"severity,omitempty"`
	AffectedService *string    `json:"affected_service,omitempty"`
	Tags            *[]string  `json:"tags,omitempty"`
	Resolution      *string    `json:"resolution,omitempty"`
	AssignedTo      *string    `json:"assigned_to,omitempty"`
	ResolvedAt      *time.Time `json:"resolved_at,omitempty"`
}

// IncidentListResponse represents the paginated list response for incidents
type IncidentListResponse struct {
	Incidents  []Incident `json:"incidents"`
	Total      int        `json:"total"`
	Page       int        `json:"page"`
	PageSize   int        `json:"page_size"`
	TotalPages int        `json:"total_pages"`
}

// ToResponse converts an Incident to a response-friendly format
func (i *Incident) ToResponse() *Incident {
	return i
}

// Validate validates the CreateIncidentRequest (per SRS Section 3.8)
func (r *CreateIncidentRequest) Validate() error {
	// Title validation: required, 3-500 characters (from migration)
	if r.Title == "" {
		return fmt.Errorf("title is required")
	}
	if len(r.Title) < 3 {
		return fmt.Errorf("title must be at least 3 characters")
	}
	if len(r.Title) > 500 {
		return fmt.Errorf("title must be at most 500 characters")
	}

	// Description validation: required, 1+ characters
	if r.Description == "" {
		return fmt.Errorf("description is required")
	}

	// Service validation: required, 1-255 characters
	if r.AffectedService == "" {
		return fmt.Errorf("affected_service is required")
	}
	if len(r.AffectedService) > 255 {
		return fmt.Errorf("affected_service must be at most 255 characters")
	}

	// Tags: default to empty array if nil
	if r.Tags == nil {
		r.Tags = []string{}
	}

	// Validate status if provided
	if r.Status != "" && !IsValidStatus(r.Status) {
		return fmt.Errorf("invalid status: %s", r.Status)
	}

	// Validate priority if provided
	if r.Priority != "" && !IsValidPriority(r.Priority) {
		return fmt.Errorf("invalid priority: %s", r.Priority)
	}

	// Validate severity if provided
	if r.Severity != "" && !IsValidSeverity(r.Severity) {
		return fmt.Errorf("invalid severity: %s", r.Severity)
	}

	return nil
}

// IsValidStatus checks if the status is valid
func IsValidStatus(status string) bool {
	return status == StatusOpen || status == StatusInvestigating || 
		   status == StatusResolved || status == StatusClosed
}

// IsValidPriority checks if the priority is valid
func IsValidPriority(priority string) bool {
	return priority == PriorityLow || priority == PriorityNormal || 
		   priority == PriorityHigh || priority == PriorityUrgent
}

// IsValidSeverity checks if the severity is valid
func IsValidSeverity(severity string) bool {
	return severity == SeverityLow || severity == SeverityMedium || 
		   severity == SeverityHigh || severity == SeverityCritical
}

// IsValidStatusTransition checks if the status transition is valid per BR-001
// Valid transitions: open → investigating → resolved (forward only)
func IsValidStatusTransition(currentStatus, newStatus string) bool {
	transitions := map[string][]string{
		StatusOpen:          {StatusInvestigating, StatusResolved},
		StatusInvestigating: {StatusResolved},
		StatusResolved:      {StatusClosed, StatusOpen},
		StatusClosed:        {},
	}

	allowed, ok := transitions[currentStatus]
	if !ok {
		return false
	}

	for _, allowedStatus := range allowed {
		if newStatus == allowedStatus {
			return true
		}
	}
	return false
}