package models

import (
	"time"
)

// Skill represents a remediation knowledge entry
type Skill struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Category  string    `json:"category"`
	Tags      []string  `json:"tags"`
	Author    string    `json:"author,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// SkillListResponse represents the paginated list response for skills
type SkillListResponse struct {
	Skills     []Skill `json:"skills"`
	Total      int     `json:"total"`
	Page       int     `json:"page"`
	PageSize   int     `json:"page_size"`
	TotalPages int     `json:"total_pages"`
}

// CreateSkillRequest represents the request body for creating a skill
type CreateSkillRequest struct {
	Title    string   `json:"title"`
	Content  string   `json:"content"`
	Category string   `json:"category,omitempty"`
	Tags     []string `json:"tags,omitempty"`
}

// Validate validates the CreateSkillRequest
func (r *CreateSkillRequest) Validate() error {
	if r.Title == "" {
		return &ValidationError{Field: "title", Message: "title is required"}
	}
	if len(r.Title) < 3 {
		return &ValidationError{Field: "title", Message: "title must be at least 3 characters"}
	}
	if len(r.Title) > 255 {
		return &ValidationError{Field: "title", Message: "title must be at most 255 characters"}
	}
	if r.Content == "" {
		return &ValidationError{Field: "content", Message: "content is required"}
	}
	if len(r.Content) < 10 {
		return &ValidationError{Field: "content", Message: "content must be at least 10 characters"}
	}
	if r.Tags == nil {
		r.Tags = []string{}
	}
	return nil
}

// UpdateSkillRequest represents the request body for updating a skill
type UpdateSkillRequest struct {
	Title    *string   `json:"title,omitempty"`
	Content  *string   `json:"content,omitempty"`
	Category *string   `json:"category,omitempty"`
	Tags     *[]string `json:"tags,omitempty"`
}

// ValidationError represents a validation error
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}
