-- Migration: 001_create_users.down.sql
-- Rollback: Drop users table and indexes
-- Author: DBA Senior A

DROP INDEX IF EXISTS idx_users_email;
DROP TABLE IF EXISTS users;
DROP EXTENSION IF EXISTS "pgcrypto";
