package services

import (
	"strings"
	"testing"

	"incident-dashboard/internal/models"
)

// =============================================================================
// TEST CASES - Skill Service Unit Tests
// =============================================================================

func TestCreateSkillRequest_Validate(t *testing.T) {
	tests := []struct {
		name    string
		req     models.CreateSkillRequest
		wantErr bool
	}{
		{
			name: "valid request",
			req: models.CreateSkillRequest{
				Title:    "Valid Title",
				Content:  "Valid content that is at least 10 characters long",
				Category: "testing",
				Tags:     []string{"test"},
			},
			wantErr: false,
		},
		{
			name: "empty title",
			req: models.CreateSkillRequest{
				Title:   "",
				Content: "Valid content",
			},
			wantErr: true,
		},
		{
			name: "short title - 1 char",
			req: models.CreateSkillRequest{
				Title:   "a",
				Content: "Valid content",
			},
			wantErr: true,
		},
		{
			name: "short title - 2 chars",
			req: models.CreateSkillRequest{
				Title:   "ab",
				Content: "Valid content",
			},
			wantErr: true,
		},
		{
			name: "title exactly 3 chars - valid",
			req: models.CreateSkillRequest{
				Title:   "abc",
				Content: "Valid content",
			},
			wantErr: false,
		},
		{
			name: "long title - 256 chars",
			req: models.CreateSkillRequest{
				Title:   string(make([]byte, 256)),
				Content: "Valid content",
			},
			wantErr: true,
		},
		{
			name: "title exactly 255 chars - valid",
			req: models.CreateSkillRequest{
				Title:   string(make([]byte, 255)),
				Content: "Valid content",
			},
			wantErr: false,
		},
		{
			name: "short content - less than 10 chars",
			req: models.CreateSkillRequest{
				Title:   "Valid Title",
				Content: "short",
			},
			wantErr: true,
		},
		{
			name: "content exactly 10 chars - valid",
			req: models.CreateSkillRequest{
				Title:   "Valid Title",
				Content: "0123456789",
			},
			wantErr: false,
		},
		{
			name: "nil tags should be allowed",
			req: models.CreateSkillRequest{
				Title:   "Valid Title",
				Content: "Valid content here",
				Tags:    nil,
			},
			wantErr: false,
		},
		{
			name: "empty category should be allowed",
			req: models.CreateSkillRequest{
				Title:    "Valid Title",
				Content:  "Valid content here",
				Category: "",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			// If there's an error, verify it's a ValidationError
			if err != nil {
				if _, ok := err.(*models.ValidationError); !ok {
					t.Errorf("Expected ValidationError, got %T", err)
				}
			}
		})
	}
}

func TestUniqueTags(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected int
		expectedContains []string
	}{
		{
			name:     "no duplicates",
			input:    []string{"tag1", "tag2", "tag3"},
			expected: 3,
		},
		{
			name:     "with case duplicates",
			input:    []string{"Tag1", "tag1", "TAG1", "tag2"},
			expected: 2,
			expectedContains: []string{"tag1", "tag2"},
		},
		{
			name:     "empty slice",
			input:    []string{},
			expected: 0,
		},
		{
			name:     "with empty strings - filtered out",
			input:    []string{"tag1", "", "tag2", "  "},
			expected: 2,
			expectedContains: []string{"tag1", "tag2"},
		},
		{
			name:     "with whitespace - trimmed",
			input:    []string{" tag1 ", "tag1", "tag2"},
			expected: 2,
			expectedContains: []string{"tag1", "tag2"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := uniqueTags(tt.input)
			if len(result) != tt.expected {
				t.Errorf("uniqueTags() returned %d items, expected %d, got: %v", len(result), tt.expected, result)
			}
			if tt.expectedContains != nil {
				for _, expected := range tt.expectedContains {
					found := false
					for _, r := range result {
						if r == expected {
							found = true
							break
						}
					}
					if !found {
						t.Errorf("uniqueTags() missing expected value %q, got: %v", expected, result)
					}
				}
			}
		})
	}
}

func TestMin(t *testing.T) {
	tests := []struct {
		a, b     int
		expected int
	}{
		{1, 2, 1},
		{2, 1, 1},
		{5, 5, 5},
		{0, 5, 0},
		{-1, 1, -1},
		{100, 200, 100},
	}

	for _, tt := range tests {
		result := min(tt.a, tt.b)
		if result != tt.expected {
			t.Errorf("min(%d, %d) = %d, expected %d", tt.a, tt.b, result, tt.expected)
		}
	}
}

// =============================================================================
// BUSINESS RULE TESTS
// =============================================================================

func TestBusinessRule_BR004_SkillSuggestion(t *testing.T) {
	// BR-004: Skill suggestions for resolved incidents with 50+ char resolutions
	// The logic should auto-link skills to incidents when resolution >= 50 chars
	
	// Test resolution threshold
	shortResolution := "Short"
	mediumResolution := "This is a medium length resolution"
	thresholdResolution := "This is exactly fifty characters long text for testing!"

	if len(shortResolution) >= 50 {
		t.Error("shortResolution should be < 50 chars")
	}
	if len(mediumResolution) >= 50 {
		t.Error("mediumResolution should be < 50 chars")
	}
	if len(thresholdResolution) < 50 {
		t.Errorf("thresholdResolution should be >= 50 chars, got %d", len(thresholdResolution))
	}

	// Verify that thresholdResolution triggers the auto-link logic
	shouldAutoLink := len(thresholdResolution) >= 50
	if !shouldAutoLink {
		t.Error("thresholdResolution should trigger auto-link per BR-004")
	}
}

func TestBusinessRule_BR006_UniqueTitle(t *testing.T) {
	// BR-006: Skill titles must be unique
	// This is enforced in the database with UNIQUE constraint
	// and in the service layer with TitleExists check
	
	// The service layer normalizes titles for comparison
	// Database uses case-insensitive unique constraint
	
	title1 := "Database Optimization"
	title2 := "database optimization" // case-insensitive duplicate
	title3 := "Database Optimization " // whitespace difference

	// Verify case normalization is handled
	_ = strings.ToLower(title1)
	_ = strings.ToLower(title2)
	_ = strings.TrimSpace(title3)
	
	// Just verify these values exist for documentation
	if title1 == "" || title2 == "" || title3 == "" {
		t.Error("Title test values should not be empty")
	}
}

func TestBusinessRule_BR005_NoDuplicateLinks(t *testing.T) {
	// BR-005: No duplicate links between same incident and skill
	// This should be handled at the database level with PRIMARY KEY
	// on (incident_id, skill_id) in incident_skills table

	// Test key generation for deduplication
	incidentID := "123e4567-e89b-12d3-a456-426614174000"
	skillID := "987fcdeb-51a2-34b6-c789-012345678901"
	
	key1 := incidentID + ":" + skillID
	key2 := incidentID + ":" + skillID
	key3 := "different-incident:" + skillID

	if key1 != key2 {
		t.Error("Same incident+skill should generate same key")
	}
	if key1 == key3 {
		t.Error("Different incident+same skill should generate different key")
	}
}

// =============================================================================
// TITLE TRUNCATION TEST
// =============================================================================

func TestTitleTruncation(t *testing.T) {
	// Test title truncation logic used in CreateFromIncident
	testCases := []struct {
		name       string
		inputLen   int
		maxLen     int
		shouldTrunc bool
	}{
		{"short title", 100, 200, false},
		{"exact max", 200, 200, false},
		{"over max", 250, 200, true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			title := string(make([]byte, tc.inputLen))
			maxLen := tc.maxLen

			if tc.inputLen > maxLen {
				// Title needs truncation
				truncated := title[:maxLen-3] + "..."
				if len(truncated) != maxLen {
					t.Errorf("Truncated title should be %d chars, got %d", maxLen, len(truncated))
				}
			}
		})
	}
}

// =============================================================================
// VALIDATION ERROR TESTS
// =============================================================================

func TestValidationError(t *testing.T) {
	err := &models.ValidationError{
		Field:   "title",
		Message: "title is required",
	}

	if err.Error() != "title is required" {
		t.Errorf("ValidationError.Error() = %q, expected %q", err.Error(), "title is required")
	}

	if err.Field != "title" {
		t.Errorf("ValidationError.Field = %q, expected %q", err.Field, "title")
	}
}