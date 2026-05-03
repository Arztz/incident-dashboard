-- Migration: 002_create_incidents.down.sql
-- Rollback: Drop incidents table, trigger, and related objects
-- Author: DBA Senior A

DROP TRIGGER IF EXISTS trigger_incidents_updated_at ON incidents;
DROP FUNCTION IF EXISTS update_updated_at_column();
DROP TABLE IF EXISTS incidents;
