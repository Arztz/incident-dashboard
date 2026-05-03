-- Migration: 006_add_tsearch.up.sql
-- Adds PostgreSQL full-text search using TSVECTOR for incidents and skills
-- Author: DBA Senior A
-- Date: 2026-05-03

-- =============================================================================
-- INCIDENTS TABLE - TSVECTOR SEARCH
-- =============================================================================

-- Add tsvector column to incidents for full-text search
ALTER TABLE incidents ADD COLUMN IF NOT EXISTS search_vector tsvector;

-- Create GIN index for fast full-text search queries
CREATE INDEX idx_incidents_search_vector ON incidents USING GIN(search_vector);

-- Create trigger function to automatically update search_vector
CREATE OR REPLACE FUNCTION incidents_search_vector_update() RETURNS trigger AS $$
BEGIN
    NEW.search_vector :=
        setweight(to_tsvector('english', coalesce(NEW.title, '')), 'A') ||
        setweight(to_tsvector('english', coalesce(NEW.description, '')), 'B') ||
        setweight(to_tsvector('english', coalesce(NEW.affected_service, '')), 'C') ||
        setweight(to_tsvector('english', coalesce(array_to_string(NEW.tags, ' '), '')), 'D');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger to auto-update search_vector on INSERT or UPDATE
DROP TRIGGER IF EXISTS incidents_search_vector_trigger ON incidents;
CREATE TRIGGER incidents_search_vector_trigger
    BEFORE INSERT OR UPDATE OF title, description, affected_service, tags ON incidents
    FOR EACH ROW EXECUTE FUNCTION incidents_search_vector_update();

-- =============================================================================
-- SKILLS TABLE - TSVECTOR SEARCH
-- =============================================================================

-- Add tsvector column to skills for full-text search
ALTER TABLE skills ADD COLUMN IF NOT EXISTS search_vector tsvector;

-- Create GIN index for fast full-text search queries
CREATE INDEX idx_skills_search_vector ON skills USING GIN(search_vector);

-- Create trigger function to automatically update search_vector
CREATE OR REPLACE FUNCTION skills_search_vector_update() RETURNS trigger AS $$
BEGIN
    NEW.search_vector :=
        setweight(to_tsvector('english', coalesce(NEW.title, '')), 'A') ||
        setweight(to_tsvector('english', coalesce(NEW.content, '')), 'B') ||
        setweight(to_tsvector('english', coalesce(NEW.category, '')), 'C') ||
        setweight(to_tsvector('english', coalesce(array_to_string(NEW.tags, ' '), '')), 'D');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger to auto-update search_vector on INSERT or UPDATE
DROP TRIGGER IF EXISTS skills_search_vector_trigger ON skills;
CREATE TRIGGER skills_search_vector_trigger
    BEFORE INSERT OR UPDATE ON skills
    FOR EACH ROW EXECUTE FUNCTION skills_search_vector_update();

-- =============================================================================
-- INITIAL INDEX POPULATION (for existing data)
-- =============================================================================

-- Backfill search_vector for existing incidents
UPDATE incidents SET search_vector =
    setweight(to_tsvector('english', coalesce(title, '')), 'A') ||
    setweight(to_tsvector('english', coalesce(description, '')), 'B') ||
    setweight(to_tsvector('english', coalesce(affected_service, '')), 'C') ||
    setweight(to_tsvector('english', coalesce(array_to_string(tags, ' '), '')), 'D')
WHERE search_vector IS NULL;

-- Backfill search_vector for existing skills
UPDATE skills SET search_vector =
    setweight(to_tsvector('english', coalesce(title, '')), 'A') ||
    setweight(to_tsvector('english', coalesce(content, '')), 'B') ||
    setweight(to_tsvector('english', coalesce(category, '')), 'C') ||
    setweight(to_tsvector('english', coalesce(array_to_string(tags, ' '), '')), 'D')
WHERE search_vector IS NULL;