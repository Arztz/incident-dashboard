-- Migration: 005_create_indexes.down.sql
-- Rollback: Drop all performance indexes
-- Author: DBA Senior A

DROP INDEX IF EXISTS idx_skills_category;
DROP INDEX IF EXISTS idx_incidents_priority;
DROP INDEX IF EXISTS idx_incidents_status_created_at;
