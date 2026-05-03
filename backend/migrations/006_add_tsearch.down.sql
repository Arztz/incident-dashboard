-- Migration: 006_add_tsearch.down.sql
-- Rollback migration for PostgreSQL full-text search removal
-- Author: DBA Senior A
-- Date: 2026-05-03

-- =============================================================================
-- ROLLBACK ORDER: Triggers → Functions → Columns
-- =============================================================================

-- Drop triggers first (they depend on functions)
DROP TRIGGER IF EXISTS incidents_search_vector_trigger ON incidents;
DROP TRIGGER IF EXISTS skills_search_vector_trigger ON skills;

-- Drop trigger functions
DROP FUNCTION IF EXISTS incidents_search_vector_update();
DROP FUNCTION IF EXISTS skills_search_vector_update();

-- Drop tsvector columns (GIN indexes are automatically dropped with column)
ALTER TABLE incidents DROP COLUMN IF EXISTS search_vector;
ALTER TABLE skills DROP COLUMN IF EXISTS search_vector;