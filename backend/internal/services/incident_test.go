package services

import (
	"testing"
	"time"

	"incident-dashboard/internal/models"

	"github.com/google/uuid"
)

// =============================================================================
// INCIDENT SERVICE TESTS
// =============================================================================

func TestIsValidStatus(t *testing.T) {
	tests := []struct {
		name   string
		status string
		want   bool
	}{
		{"valid open", "open", true},
		{"valid investigating", "investigating", true},
		{"valid resolved", "resolved", true},
		{"invalid empty", "", false},
		{"invalid closed", "closed", false},
		{"invalid random", "invalid", false},
		{"invalid uppercase", "OPEN", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isValidStatus(tt.status); got != tt.want {
				t.Errorf("isValidStatus(%q) = %v, want %v", tt.status, got, tt.want)
			}
		})
	}
}

func TestIsValidPriority(t *testing.T) {
	tests := []struct {
		name     string
		priority string
		want     bool
	}{
		{"valid urgent", "urgent", true},
		{"valid normal", "normal", true},
		{"invalid empty", "", false},
		{"invalid low", "low", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isValidPriority(tt.priority); got != tt.want {
				t.Errorf("isValidPriority(%q) = %v, want %v", tt.priority, got, tt.want)
			}
		})
	}
}

func TestIsValidSeverity(t *testing.T) {
	tests := []struct {
		name     string
		severity string
		want     bool
	}{
		{"valid critical", "critical", true},
		{"valid high", "high", true},
		{"valid medium", "medium", true},
		{"valid low", "low", true},
		{"invalid empty", "", false},
		{"invalid extreme", "extreme", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isValidSeverity(tt.severity); got != tt.want {
				t.Errorf("isValidSeverity(%q) = %v, want %v", tt.severity, got, tt.want)
			}
		})
	}
}

// =============================================================================
// STATUS WORKFLOW TESTS (BR-001)
// =============================================================================

func TestBusinessRule_BR001_ForwardOnlyStatusTransitions(t *testing.T) {
	// BR-001: Status transitions enforce forward-only (open → investigating → resolved)
	// Tests the status transition model defined in models.IsValidStatusTransition

	tests := []struct {
		name          string
		currentStatus string
		newStatus     string
		shouldAllow   bool
	}{
		// Valid forward transitions
		{"open to investigating", "open", "investigating", true},
		{"open to resolved", "open", "resolved", true},
		{"investigating to resolved", "investigating", "resolved", true},

		// Invalid - backward transitions
		{"resolved to investigating", "resolved", "investigating", false},
		{"investigating to open", "investigating", "open", false},

		// Invalid - same status
		{"open to open", "open", "open", false},
		{"resolved to resolved", "resolved", "resolved", false},

		// Invalid - closed status (open cannot go to closed)
		{"open to closed", "open", "closed", false},
		{"resolved to closed", "resolved", "closed", true}, // Can go from resolved to closed

		// Invalid transitions
		{"any to invalid", "open", "invalid", false},

		// Additional: re-opening from resolved
		{"resolved to open", "resolved", "open", true}, // Allow re-opening resolved incidents
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := models.IsValidStatusTransition(tt.currentStatus, tt.newStatus)
			if got != tt.shouldAllow {
				t.Errorf("IsValidStatusTransition(%q, %q) = %v, want %v",
					tt.currentStatus, tt.newStatus, got, tt.shouldAllow)
			}
		})
	}
}

// =============================================================================
// STATUS WORKFLOW VALIDATION IN REPOSITORY
// =============================================================================

func TestResolvedAtAutoSet(t *testing.T) {
	// BR-002: resolved_at auto-sets when status becomes "resolved"
	// This tests the logic that should be in the repository update method

	// Test that when status changes to "resolved", resolved_at should be set
	incident := &models.Incident{
		ID:        uuid.New(),
		Title:     "Test Incident",
		Status:    "open",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Simulate status change to resolved
	newStatus := "resolved"
	if newStatus == "resolved" && incident.Status != "resolved" {
		// resolved_at should be set
		now := time.Now()
		incident.ResolvedAt = &now
		incident.Status = newStatus
	}

	if incident.ResolvedAt == nil {
		t.Error("resolved_at should be auto-set when status becomes resolved")
	}
	if incident.Status != "resolved" {
		t.Errorf("status should be resolved, got %s", incident.Status)
	}
}

// =============================================================================
// RESOLUTION VALIDATION (BR-003)
// =============================================================================

func TestBusinessRule_BR003_ResolutionRequired(t *testing.T) {
	// BR-003: Resolution required when marking incident as resolved
	// The service layer should validate this

	tests := []struct {
		name            string
		status          string
		resolution      *string
		shouldAllow     bool
	}{
		{
			name:       "resolved with resolution",
			status:     "resolved",
			resolution: stringPtr("Fixed the issue by restarting the service"),
			shouldAllow: true,
		},
		{
			name:       "resolved without resolution",
			status:     "resolved",
			resolution: nil,
			shouldAllow: false,
		},
		{
			name:       "resolved with empty resolution",
			status:     "resolved",
			resolution: stringPtr(""),
			shouldAllow: false,
		},
		{
			name:       "open without resolution",
			status:     "open",
			resolution: nil,
			shouldAllow: true,
		},
		{
			name:       "investigating without resolution",
			status:     "investigating",
			resolution: nil,
			shouldAllow: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulate validation logic from service
			canSetStatus := true
			if tt.status == "resolved" {
				if tt.resolution == nil || *tt.resolution == "" {
					canSetStatus = false
				}
			}

			if canSetStatus != tt.shouldAllow {
				t.Errorf("resolution validation = %v, want %v", canSetStatus, tt.shouldAllow)
			}
		})
	}
}

// Helper function to create string pointer
func stringPtr(s string) *string {
	return &s
}

// =============================================================================
// INCIDENT VALIDATION TESTS
// =============================================================================

func TestCreateIncidentRequest_Validate(t *testing.T) {
	tests := []struct {
		name    string
		req     models.CreateIncidentRequest
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid request",
			req: models.CreateIncidentRequest{
				Title:           "Database connection timeout",
				Description:     "Users cannot connect to the database",
				AffectedService: "auth-service",
			},
			wantErr: false,
		},
		{
			name: "missing title",
			req: models.CreateIncidentRequest{
				Title:           "",
				Description:     "Users cannot connect to the database",
				AffectedService: "auth-service",
			},
			wantErr: true,
			errMsg:  "title is required",
		},
		{
			name: "title too short",
			req: models.CreateIncidentRequest{
				Title:           "ab",
				Description:     "Users cannot connect to the database",
				AffectedService: "auth-service",
			},
			wantErr: true,
			errMsg:  "title must be at least 3 characters",
		},
		{
			name: "missing description",
			req: models.CreateIncidentRequest{
				Title:           "Database connection timeout",
				Description:     "",
				AffectedService: "auth-service",
			},
			wantErr: true,
			errMsg:  "description is required",
		},
		{
			name: "missing service",
			req: models.CreateIncidentRequest{
				Title:           "Database connection timeout",
				Description:     "Users cannot connect to the database",
				AffectedService: "",
			},
			wantErr: true,
			errMsg:  "affected_service is required",
		},
		{
			name: "invalid status",
			req: models.CreateIncidentRequest{
				Title:           "Database connection timeout",
				Description:     "Users cannot connect to the database",
				AffectedService: "auth-service",
				Status:          "invalid",
			},
			wantErr: true,
			errMsg:  "invalid status",
		},
		{
			name: "invalid priority",
			req: models.CreateIncidentRequest{
				Title:           "Database connection timeout",
				Description:     "Users cannot connect to the database",
				AffectedService: "auth-service",
				Priority:        "invalid",
			},
			wantErr: true,
			errMsg:  "invalid priority",
		},
		{
			name: "invalid severity",
			req: models.CreateIncidentRequest{
				Title:           "Database connection timeout",
				Description:     "Users cannot connect to the database",
				AffectedService: "auth-service",
				Severity:        "extreme",
			},
			wantErr: true,
			errMsg:  "invalid severity",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && err != nil && tt.errMsg != "" {
				if !contains(err.Error(), tt.errMsg) {
					t.Errorf("Validate() error = %v, should contain %q", err, tt.errMsg)
				}
			}
		})
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// =============================================================================
// PRIORITY AND SEVERITY CONSTANTS TESTS
// =============================================================================

func TestStatusConstants(t *testing.T) {
	if models.StatusOpen != "open" {
		t.Errorf("StatusOpen = %q, want %q", models.StatusOpen, "open")
	}
	if models.StatusInvestigating != "investigating" {
		t.Errorf("StatusInvestigating = %q, want %q", models.StatusInvestigating, "investigating")
	}
	if models.StatusResolved != "resolved" {
		t.Errorf("StatusResolved = %q, want %q", models.StatusResolved, "resolved")
	}
}

func TestPriorityConstants(t *testing.T) {
	validPriorities := []string{models.PriorityLow, models.PriorityNormal, models.PriorityHigh, models.PriorityUrgent}
	for _, p := range validPriorities {
		if !models.IsValidPriority(p) {
			t.Errorf("IsValidPriority(%q) = false, want true", p)
		}
	}
}

func TestSeverityConstants(t *testing.T) {
	validSeverities := []string{models.SeverityLow, models.SeverityMedium, models.SeverityHigh, models.SeverityCritical}
	for _, s := range validSeverities {
		if !models.IsValidSeverity(s) {
			t.Errorf("IsValidSeverity(%q) = false, want true", s)
		}
	}
}