-- Migration: 004_create_incident_skills.up.sql
-- Creates the junction table for many-to-many incident-skill relationships
-- Author: DBA Senior A

CREATE TABLE IF NOT EXISTS incident_skills (
    incident_id UUID NOT NULL REFERENCES incidents(id) ON DELETE CASCADE,
    skill_id UUID NOT NULL REFERENCES skills(id) ON DELETE CASCADE,
    PRIMARY KEY (incident_id, skill_id)
);

-- Create indexes for efficient lookups
CREATE INDEX idx_incident_skills_incident ON incident_skills(incident_id);
CREATE INDEX idx_incident_skills_skill ON incident_skills(skill_id);
