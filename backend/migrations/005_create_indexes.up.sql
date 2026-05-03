-- Migration: 005_create_indexes.up.sql
-- Creates additional indexes for query optimization
-- Author: DBA Senior A

-- Composite index for filtering incidents by status with newest first
CREATE INDEX idx_incidents_status_created_at ON incidents(status, created_at DESC);

-- Index on priority for fast priority-based filtering
CREATE INDEX idx_incidents_priority ON incidents(priority);

-- Index on category for skills browsing
CREATE INDEX idx_skills_category ON skills(category);
