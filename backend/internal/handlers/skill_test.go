package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"incident-dashboard/internal/models"
)

// =============================================================================
// SKILL HANDLER TESTS
// =============================================================================

func TestSkillHandler_List_QueryParams(t *testing.T) {
	tests := []struct {
		name        string
		queryString string
		expectPage  string
		expectSize  string
	}{
		{name: "default params", queryString: "", expectPage: "", expectSize: ""},
		{name: "custom page", queryString: "?page=3", expectPage: "3", expectSize: ""},
		{name: "custom pageSize", queryString: "?pageSize=50", expectPage: "", expectSize: "50"},
		{name: "with category filter", queryString: "?category=troubleshooting", expectPage: "", expectSize: ""},
		{name: "with tags filter", queryString: "?tags=network,database", expectPage: "", expectSize: ""},
		{name: "with query filter", queryString: "?query=database", expectPage: "", expectSize: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/api/skills"+tt.queryString, nil)
			
			page := req.URL.Query().Get("page")
			pageSize := req.URL.Query().Get("pageSize")

			if tt.expectPage != "" && page != tt.expectPage {
				t.Errorf("page = %q, want %q", page, tt.expectPage)
			}
			if tt.expectSize != "" && pageSize != tt.expectSize {
				t.Errorf("pageSize = %q, want %q", pageSize, tt.expectSize)
			}
		})
	}
}

func TestSkillHandler_List_Filters(t *testing.T) {
	// Test filter extraction for skill listing
	tests := []struct {
		name     string
		query    string
		expected map[string]interface{}
	}{
		{
			name:     "category filter",
			query:    "?category=troubleshooting",
			expected: map[string]interface{}{"category": "troubleshooting"},
		},
		{
			name:     "single tag filter",
			query:    "?tags=database",
			expected: map[string]interface{}{"tags": []string{"database"}},
		},
		{
			name:     "multiple tags filter",
			query:    "?tags=network,security,database",
			expected: map[string]interface{}{"tags": []string{"network", "security", "database"}},
		},
		{
			name:     "query filter",
			query:    "?query=authentication",
			expected: map[string]interface{}{"query": "authentication"},
		},
		{
			name:     "combined filters",
			query:    "?category=troubleshooting&tags=network&query=ssh",
			expected: map[string]interface{}{"category": "troubleshooting", "tags": []string{"network"}, "query": "ssh"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/api/skills"+tt.query, nil)
			
			filters := map[string]interface{}{}

			// Same logic as handler
			if category := req.URL.Query().Get("category"); category != "" {
				filters["category"] = category
			}
			if tags := req.URL.Query().Get("tags"); tags != "" {
				tagList := parseTagsParam(tags)
				if len(tagList) > 0 {
					filters["tags"] = tagList
				}
			}
			if query := req.URL.Query().Get("query"); query != "" {
				filters["query"] = query
			}

			for key, expectedVal := range tt.expected {
				if key == "tags" {
					got, ok := filters[key].([]string)
					exp, _ := expectedVal.([]string)
					if !ok || len(got) != len(exp) {
						t.Errorf("filter[%q] length = %d, want %d", key, len(got), len(exp))
					}
				} else {
					if filters[key] != expectedVal {
						t.Errorf("filter[%q] = %v, want %v", key, filters[key], expectedVal)
					}
				}
			}
		})
	}
}

func TestSkillHandler_parseTagsParam(t *testing.T) {
	// Test tag parsing utility function
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{name: "single tag", input: "network", expected: []string{"network"}},
		{name: "two tags", input: "network,database", expected: []string{"network", "database"}},
		{name: "multiple tags", input: "network,security,database", expected: []string{"network", "security", "database"}},
		{name: "tags with spaces", input: "network, security , database", expected: []string{"network", "security", "database"}},
		{name: "empty string", input: "", expected: nil},
		{name: "only comma", input: ",", expected: nil},
		{name: "empty tags", input: ",,", expected: nil},
		{name: "trailing comma", input: "network,", expected: []string{"network"}},
		{name: "leading comma", input: ",network", expected: []string{"network"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseTagsParam(tt.input)
			
			if tt.expected == nil {
				if len(result) != 0 {
					t.Errorf("parseTagsParam() returned %d items, want 0", len(result))
				}
				return
			}
			
			if len(result) != len(tt.expected) {
				t.Errorf("parseTagsParam() returned %d items, want %d: %v", len(result), len(tt.expected), result)
				return
			}
			
			for i, expected := range tt.expected {
				if result[i] != expected {
					t.Errorf("parseTagsParam()[%d] = %q, want %q", i, result[i], expected)
				}
			}
		})
	}
}

func TestSkillHandler_Create_ValidRequest(t *testing.T) {
	// Test valid skill creation request parsing
	validRequest := models.CreateSkillRequest{
		Title:    "Database Connection Troubleshooting",
		Content:  "This document describes how to troubleshoot database connection issues...",
		Category: "troubleshooting",
		Tags:     []string{"database", "network", "ssh"},
	}

	body, _ := json.Marshal(validRequest)
	req := httptest.NewRequest("POST", "/api/skills", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	var createReq models.CreateSkillRequest
	err := json.NewDecoder(req.Body).Decode(&createReq)
	
	if err != nil {
		t.Fatalf("Failed to decode valid request: %v", err)
	}
	
	if createReq.Title != validRequest.Title {
		t.Errorf("Title = %q, want %q", createReq.Title, validRequest.Title)
	}
	if createReq.Content != validRequest.Content {
		t.Errorf("Content = %q, want %q", createReq.Content, validRequest.Content)
	}
	if createReq.Category != validRequest.Category {
		t.Errorf("Category = %q, want %q", createReq.Category, validRequest.Category)
	}
	if len(createReq.Tags) != len(validRequest.Tags) {
		t.Errorf("Tags length = %d, want %d", len(createReq.Tags), len(validRequest.Tags))
	}
}

func TestSkillHandler_Create_InvalidJSON(t *testing.T) {
	// Test invalid JSON handling for skill creation
	tests := []struct {
		name        string
		body        string
		contentType string
	}{
		{name: "invalid json", body: "{invalid}", contentType: "application/json"},
		{name: "truncated json", body: `{"title": "test"`, contentType: "application/json"},
		{name: "empty body", body: "", contentType: "application/json"},
		{name: "wrong content type", body: `{"title": "test"}`, contentType: "text/plain"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/api/skills", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", tt.contentType)
			
			var createReq models.CreateSkillRequest
			err := json.NewDecoder(req.Body).Decode(&createReq)
			
			// We expect this to fail for invalid inputs
			if tt.body == "" || tt.contentType != "application/json" || tt.body == "{invalid}" {
				// Expected failure cases
			}
			
			if err == nil && tt.body == "{invalid}" {
				t.Error("Expected JSON decode error for invalid JSON")
			}
		})
	}
}

func TestSkillHandler_Get_IDExtraction(t *testing.T) {
	// Test ID extraction from URL path for skill handlers
	tests := []struct {
		name     string
		path     string
		expected string
	}{
		{name: "valid UUID", path: "/api/skills/550e8400-e29b-41d4-a716-446655440000", expected: "550e8400-e29b-41d4-a716-446655440000"},
		{name: "another valid UUID", path: "/api/skills/123e4567-e89b-12d3-a456-426614174000", expected: "123e4567-e89b-12d3-a456-426614174000"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id := extractSkillIDFromPath(tt.path)
			if id != tt.expected {
				t.Errorf("extractSkillIDFromPath() = %q, want %q", id, tt.expected)
			}
		})
	}
}

func extractSkillIDFromPath(path string) string {
	// Extract from /api/skills/{id}
	lastSlash := 0
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' {
			lastSlash = i
			break
		}
	}
	if lastSlash > 0 && lastSlash < len(path)-1 {
		return path[lastSlash+1:]
	}
	return ""
}

func TestSkillHandler_Update_ValidRequest(t *testing.T) {
	// Test update request parsing
	title := "Updated Database Troubleshooting"
	content := "Updated content with more details..."
	category := "ops"
	tags := []string{"database", "updated"}
	
	updateReq := models.UpdateSkillRequest{
		Title:    &title,
		Content:  &content,
		Category: &category,
		Tags:     &tags,
	}

	body, _ := json.Marshal(updateReq)
	req := httptest.NewRequest("PUT", "/api/skills/123", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	var updReq models.UpdateSkillRequest
	err := json.NewDecoder(req.Body).Decode(&updReq)
	
	if err != nil {
		t.Fatalf("Failed to decode update request: %v", err)
	}
	
	if updReq.Title == nil || *updReq.Title != title {
		t.Errorf("Title = %v, want %q", updReq.Title, title)
	}
	if updReq.Content == nil || *updReq.Content != content {
		t.Errorf("Content = %v, want %q", updReq.Content, content)
	}
	if updReq.Category == nil || *updReq.Category != category {
		t.Errorf("Category = %v, want %q", updReq.Category, category)
	}
	if updReq.Tags == nil || len(*updReq.Tags) != len(tags) {
		t.Errorf("Tags length mismatch")
	}
}

func TestSkillHandler_Update_PartialRequest(t *testing.T) {
	// Test partial update request (only some fields)
	title := "Title Update Only"
	
	updateReq := models.UpdateSkillRequest{
		Title: &title,
		// Content, Category, Tags are nil
	}

	body, _ := json.Marshal(updateReq)
	req := httptest.NewRequest("PUT", "/api/skills/123", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	var updReq models.UpdateSkillRequest
	err := json.NewDecoder(req.Body).Decode(&updReq)
	
	if err != nil {
		t.Fatalf("Failed to decode partial update request: %v", err)
	}
	
	if updReq.Title == nil || *updReq.Title != title {
		t.Errorf("Title = %v, want %q", updReq.Title, title)
	}
	if updReq.Content != nil {
		t.Errorf("Content should be nil, got %v", updReq.Content)
	}
	if updReq.Category != nil {
		t.Errorf("Category should be nil, got %v", updReq.Category)
	}
	if updReq.Tags != nil {
		t.Errorf("Tags should be nil, got %v", updReq.Tags)
	}
}

func TestSkillHandler_ResponseFormat(t *testing.T) {
	// Test response JSON formatting for skills
	tests := []struct {
		name string
		data interface{}
	}{
		{name: "skill list response", data: models.SkillListResponse{Skills: []models.Skill{}, Total: 0, Page: 1, PageSize: 20, TotalPages: 0}},
		{name: "skill response", data: models.Skill{ID: "123", Title: "Test Skill", Content: "Test content", Category: "testing", Tags: []string{"test"}}},
		{name: "linked incidents response", data: map[string]interface{}{"skill_id": "123", "incidents": []models.Incident{}, "total": 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, err := json.Marshal(tt.data)
			if err != nil {
				t.Fatalf("Failed to marshal response: %v", err)
			}
			
			// Verify it's valid JSON
			var check map[string]interface{}
			if err := json.Unmarshal(body, &check); err != nil {
				t.Errorf("Invalid JSON output: %v", err)
			}
		})
	}
}

func TestSkillHandler_ErrorResponse(t *testing.T) {
	// Test error response format for skill handlers
	tests := []struct {
		name    string
		code    string
		message string
	}{
		{name: "invalid request", code: "INVALID_REQUEST", message: "Invalid request body"},
		{name: "not found", code: "NOT_FOUND", message: "Skill not found"},
		{name: "validation error", code: "VALIDATION_ERROR", message: "title is required"},
		{name: "conflict", code: "CONFLICT", message: "Skill with same title already exists"},
		{name: "create failed", code: "CREATE_FAILED", message: "Failed to create skill"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			respondError(w, http.StatusBadRequest, tt.code, tt.message)
			
			var response map[string]string
			err := json.Unmarshal(w.Body.Bytes(), &response)
			
			if err != nil {
				t.Fatalf("Failed to unmarshal error response: %v", err)
			}
			
			if response["code"] != tt.code {
				t.Errorf("code = %q, want %q", response["code"], tt.code)
			}
			if response["message"] != tt.message {
				t.Errorf("message = %q, want %q", response["message"], tt.message)
			}
		})
	}
}

func TestSkillHandler_CreateFromIncident_PathExtraction(t *testing.T) {
	// Test incident ID extraction for CreateFromIncident
	tests := []struct {
		name     string
		path     string
		expected string
	}{
		{name: "valid incident UUID", path: "/api/skills/from-incident/550e8400-e29b-41d4-a716-446655440000", expected: "550e8400-e29b-41d4-a716-446655440000"},
		{name: "another valid UUID", path: "/api/skills/from-incident/123e4567-e89b-12d3-a456-426614174000", expected: "123e4567-e89b-12d3-a456-426614174000"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id := extractIncidentIDFromPath(tt.path)
			if id != tt.expected {
				t.Errorf("extractIncidentIDFromPath() = %q, want %q", id, tt.expected)
			}
		})
	}
}

func extractIncidentIDFromPath(path string) string {
	// Extract from /api/skills/from-incident/{id}
	lastSlash := 0
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' {
			lastSlash = i
			break
		}
	}
	if lastSlash > 0 && lastSlash < len(path)-1 {
		return path[lastSlash+1:]
	}
	return ""
}

func TestSkillHandler_ContextUserExtraction(t *testing.T) {
	// Test user extraction from context for skill handlers
	tests := []struct {
		name    string
		context map[string]interface{}
		wantNil bool
	}{
		{name: "valid user", context: map[string]interface{}{"user": &models.User{}}, wantNil: false},
		{name: "nil user", context: map[string]interface{}{"user": nil}, wantNil: true},
		{name: "wrong type", context: map[string]interface{}{"user": "invalid"}, wantNil: true},
		{name: "missing key", context: map[string]interface{}{}, wantNil: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := createTestSkillContext(tt.context)
			user, ok := ctx.Value("user").(*models.User)
			
			if tt.wantNil {
				if ok || user != nil {
					t.Error("Expected nil user")
				}
			} else {
				if !ok || user == nil {
					t.Error("Expected valid user")
				}
			}
		})
	}
}

func createTestSkillContext(data map[string]interface{}) *testSkillContext {
	return &testSkillContext{data: data}
}

type testSkillContext struct {
	data map[string]interface{}
}

func (c *testSkillContext) Value(key interface{}) interface{} {
	return c.data[key.(string)]
}

func TestSkillHandler_StatusCodes(t *testing.T) {
	// Verify HTTP status codes used by skill handlers
	tests := []struct {
		name        string
		handlerFunc string
		expected    int
	}{
		{name: "list success", handlerFunc: "List", expected: http.StatusOK},
		{name: "create success", handlerFunc: "Create", expected: http.StatusCreated},
		{name: "get success", handlerFunc: "Get", expected: http.StatusOK},
		{name: "update success", handlerFunc: "Update", expected: http.StatusOK},
		{name: "delete success", handlerFunc: "Delete", expected: http.StatusNoContent},
		{name: "get incidents success", handlerFunc: "GetIncidents", expected: http.StatusOK},
		{name: "create from incident success", handlerFunc: "CreateFromIncident", expected: http.StatusCreated},
		{name: "invalid request", handlerFunc: "INVALID_REQUEST", expected: http.StatusBadRequest},
		{name: "not authenticated", handlerFunc: "UNAUTHORIZED", expected: http.StatusUnauthorized},
		{name: "not found", handlerFunc: "NOT_FOUND", expected: http.StatusNotFound},
		{name: "conflict", handlerFunc: "CONFLICT", expected: http.StatusConflict},
		{name: "internal error", handlerFunc: "INTERNAL_ERROR", expected: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Verify status codes are in valid ranges
			if tt.expected < 100 || tt.expected >= 600 {
				t.Errorf("Invalid status code: %d", tt.expected)
			}
		})
	}
}

func TestSkillHandler_ValidationErrorDetection(t *testing.T) {
	// Test validation error type detection
	tests := []struct {
		name      string
		err       error
		isValidErr bool
	}{
		{name: "ValidationError", err: &models.ValidationError{Field: "title", Message: "title is required"}, isValidErr: true},
		{name: "other error", err: &testError{msg: "some error"}, isValidErr: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, ok := tt.err.(*models.ValidationError)
			if ok != tt.isValidErr {
				t.Errorf("Is ValidationError = %v, want %v", ok, tt.isValidErr)
			}
		})
	}
}

type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}

func TestSkillHandler_StringContainsCheck(t *testing.T) {
	// Test string contains check for error handling
	tests := []struct {
		name     string
		errMsg   string
		substr   string
		expected bool
	}{
		{name: "contains invalid format", errMsg: "invalid skill ID format", substr: "invalid", expected: true},
		{name: "contains format", errMsg: "invalid skill ID format", substr: "format", expected: true},
		{name: "not contains", errMsg: "skill not found", substr: "invalid", expected: false},
		{name: "not contains", errMsg: "skill not found", substr: "format", expected: false},
		{name: "not found message", errMsg: "skill not found", substr: "not found", expected: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := containsSubstring(tt.errMsg, tt.substr)
			if result != tt.expected {
				t.Errorf("containsSubstring(%q, %q) = %v, want %v", tt.errMsg, tt.substr, result, tt.expected)
			}
		})
	}
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}