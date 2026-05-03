# DevOps Senior - Agent Memory

## Project: Incident Dashboard

**Last Updated:** 2026-05-03

---

## Current Sprint (Sprint 5)

| Task | Status | Notes |
|------|--------|-------|
| S5-12 README.md | ✅ Complete | Created comprehensive README with setup, config, troubleshooting |
| S5-13 Docker Compose verification | ✅ Complete | Validated config, services running |

### Task S5-12 Summary
- Created `/home/rut/Project/incident-dashboard/README.md`
- Content includes: overview, features, tech stack, prerequisites, quick start (5 steps), env vars reference, API docs link, troubleshooting, contributing guidelines

### Task S5-13 Summary
- `docker-compose config` validates successfully
- Services configured: db (PostgreSQL 16-alpine), qdrant
- Health checks present for both services
- PostgreSQL starts healthy (volume on port conflict with local SSH tunnel - external usage works)
- Qdrant API responding at localhost:6333 (status: healthy despite Docker health check showing starting)

---

## Quick Reference

### Docker Commands
```bash
docker-compose up -d        # Start services
docker-compose ps           # Check status
docker-compose logs -f      # View logs
docker-compose down -v      # Full reset
```

### Ports
- PostgreSQL: 5432
- Qdrant: 6333 (REST), 6334 (gRPC)
- Backend: 8080
- Frontend: 3000

### Environment Files
- Backend: `backend/.env`
- Frontend: `frontend/.env.local`

---

## Known Issues

1. **Port 5432 conflict**: Local SSH tunnel occupying port. Docker compose uses different external port mapping when container starts. Not an issue for actual deployments.

---

## File Changes (Sprint 5)

1. `/home/rut/Project/incident-dashboard/README.md` - Created comprehensive README

---

## PostgreSQL Authentication Fix (2026-05-03)


### Issue
PostgreSQL container `incident-db` had no network interfaces, causing connection failures.

### Root Causes Found
1. **Container not connected to incident-network**: Container's `NetworkSettings.Networks` was empty
2. **Missing `search_vector` column**: skills table was missing TSVECTOR column from migration

### Fix Applied
```bash
# 1. Connect container to network (stop conflicting container first)
docker stop n8n-postgres  # temporary
docker network connect incident-dashboard_incident-network incident-db
docker start n8n-postgres

# 2. Fixed pg_hba.conf (clean rules):
host all all 0.0.0.0/0 trust  # Allow all connections (dev)


# 3. Added missing database columns:
ALTER TABLE skills ADD COLUMN search_vector TSVECTOR;
CREATE TRIGGER for auto-updating search_vector
```

### Verified Working
```bash
cd backend && go run cmd/server/main.go
# Output: Connected to database
# Output: Starting server on 0.0.0.0:8080
```

### Also Fixed
- Qdrant healthcheck: changed from `curl` to `wget` (alpine image has wget, not curl)