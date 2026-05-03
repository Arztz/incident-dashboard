-- Migration: 004_create_incident_skills.down.sql
-- Rollback: Drop incident_skills junction table and indexes
-- Author: DBA Senior A

DROP INDEX IF EXISTS idx_incident_skills_skill;
DROP INDEX IF EXISTS idx_incident_skills_incident;
DROP TABLE IF EXISTS incident_skills;
