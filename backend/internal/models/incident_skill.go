package models

import (
	"time"

	"github.com/google/uuid"
)

// IncidentSkill represents the many-to-many relationship between incidents and skills
type IncidentSkill struct {
	IncidentID uuid.UUID `json:"incident_id"`
	SkillID    uuid.UUID `json:"skill_id"`
	CreatedAt  time.Time `json:"created_at"`
}

// LinkSkillRequest represents the request body for linking a skill to an incident
type LinkSkillRequest struct {
	SkillID string `json:"skill_id" validate:"required,uuid"`
}

// SkillLinkResponse represents the response when linking a skill
type SkillLinkResponse struct {
	IncidentID   uuid.UUID `json:"incident_id"`
	SkillID     uuid.UUID `json:"skill_id"`
	SkillTitle  string    `json:"skill_title"`
	CreatedAt   time.Time `json:"created_at"`
}