-- Migration: 003_create_skills.down.sql
-- Rollback: Drop skills table, trigger, and related objects
-- Author: DBA Senior A

DROP TRIGGER IF EXISTS trigger_skills_updated_at ON skills;
DROP FUNCTION IF EXISTS update_skills_updated_at_column();
DROP TABLE IF EXISTS skills;
