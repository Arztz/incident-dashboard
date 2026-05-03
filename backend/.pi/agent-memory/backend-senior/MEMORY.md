---
name: backend-senior-memory
description: Backend Senior Agent Memory Index
type: user
---

# Backend Senior Agent Memory

## Project Overview
- **Project:** Incident Dashboard (backend in Go)
- **Location:** `/home/rut/Project/incident-dashboard/backend`
- **Tech Stack:** Go with chi router, PostgreSQL, bcrypt, JWT, Qdrant (vector search)

## Current State (as of 2026-05-03)
- Build passes: `go build ./...` succeeds
- Vet passes: `go vet ./...` succeeds
- **Sprint 5 Backend Polish COMPLETE**
  - S5-1: Status workflow verification ✓
  - S5-11: OpenAPI/Swagger documentation ✓
  - S5-15: Unit tests for core business logic ✓

## Architecture
```
cmd/server/main.go           → Entry point, wires components, serves Swagger UI
internal/
├── config/config.go         → Configuration loading
├── models/
│   ├── user.go              → User struct, request/response types
│   ├── errors.go            → Custom errors, API error responses
│   ├── incident.go          → Incident struct, request/response types, validation
│   ├── incident_skill.go    → IncidentSkillLink, LinkSkillRequest types
│   └── skill.go            → Skill struct, request/response types
├── repositories/
│   ├── user.go             → User CRUD operations with PostgreSQL
│   ├── incident.go          → Incident CRUD, skill linking operations
│   ├── skill.go            → Skills CRUD with full-text search (NEW)
│   ├── search.go            → Full-text search with PostgreSQL TSVECTOR
│   ├── semantic_search.go   → Semantic search with Qdrant (vector search)
│   └── qdrant.go           → Qdrant client wrapper
├── services/
│   ├── auth.go             → JWT generation/validation, bcrypt hashing
│   ├── auth_test.go         → Auth service unit tests
│   ├── incident.go         → Incident business logic, status transitions
│   ├── incident_test.go    → Incident service unit tests
│   ├── skill.go            → Skills business logic (NEW)
│   ├── skill_test.go       → Skill service unit tests
│   └── embedding.go        → Text-to-vector conversion (OpenAI/Ollama)
├── handlers/
│   ├── auth.go             → Login, Register, Me, Logout endpoints (with Swagger annotations)
│   ├── incidents.go        → Incident CRUD HTTP handlers (with Swagger annotations)
│   ├── skills.go           → Skills CRUD HTTP handlers (with Swagger annotations)
│   └── search.go           → Unified search and related incidents endpoints (with Swagger annotations)
└── middleware/
    ├── auth.go              → JWT auth middleware, optional auth, role guards
    └── logging.go           → Request logging middleware
```

## API Endpoints (Implemented with Swagger Docs)

### Authentication
| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| POST | `/api/auth/login` | No | Login with email/password or Google OAuth |
| POST | `/api/auth/register` | No | Create new user account |
| POST | `/api/auth/logout` | No | Logout (client-side token removal) |
| GET | `/api/auth/me` | Yes | Get current authenticated user |

### Incidents
| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| GET | `/api/incidents` | Yes | List incidents with pagination/filters |
| POST | `/api/incidents` | Yes | Create new incident |
| GET | `/api/incidents/:id` | Yes | Get incident by ID with linked skills |
| PUT | `/api/incidents/:id` | Yes | Update incident |
| DELETE | `/api/incidents/:id` | Yes | Delete incident |
| POST | `/api/incidents/:id/skills` | Yes | Link skill to incident |
| DELETE | `/api/incidents/:id/skills/:skillId` | Yes | Unlink skill from incident |

### Skills
| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| GET | `/api/skills` | Yes | List skills with pagination/filters |
| POST | `/api/skills` | Yes | Create new skill |
| GET | `/api/skills/:id` | Yes | Get skill by ID |
| PUT | `/api/skills/:id` | Yes | Update skill |
| DELETE | `/api/skills/:id` | Yes | Delete skill |
| GET | `/api/skills/:id/incidents` | Yes | Get incidents linked to skill |
| POST | `/api/skills/from-incident/:id` | Yes | Create skill from resolved incident |

### Search
| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| GET | `/api/search` | Yes | Unified search (full-text + semantic) |
| GET | `/api/search/related/:id` | Yes | Find similar incidents |
| GET | `/api/search/suggestions` | Yes | Auto-complete suggestions |
| GET | `/api/search/stats` | Yes | Search index statistics |

### Documentation
| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| GET | `/api/docs` | No | Swagger JSON spec |
| GET | `/api/docs/ui` | No | Swagger UI |
| GET | `/health` | No | Health check endpoint |

## Business Rules Implemented
- **BR-001:** Status transitions open → investigating → resolved (forward only, can re-open from resolved)
- **BR-002:** resolved_at auto-sets when status becomes "resolved"
- **BR-003:** Resolution required when marking incident as resolved
- **BR-004:** Skill suggestions for resolved incidents with 50+ char resolutions
- **BR-005:** No duplicate links between same incident and skill
- **BR-006:** Skill titles must be unique
- **BR-007:** Session timeout: 24 hours

## Key Implementation Details
- **JWT Expiry:** 24 hours (per BR-007)
- **Bcrypt Cost:** 12 (per SRS Section 3.4)
- **First User:** Becomes admin (auto-promotion)
- **Password Validation:** Minimum 8 characters (per SRS data rules)
- **Status Values:** open, investigating, resolved, closed
- **Priority Values:** urgent, normal (low, high also accepted)
- **Severity Values:** critical, high, medium, low

### Skills Table Schema
```sql
CREATE TABLE skills (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  title VARCHAR(255) NOT NULL UNIQUE,
  content TEXT NOT NULL,
  category VARCHAR(100),
  tags TEXT[],
  author_id UUID REFERENCES users(id),
  created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
  updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
  search_vector TSVECTOR
)
```

### Search Implementation
- **Full-text:** PostgreSQL TSVECTOR with GIN index
- **Semantic:** Qdrant vector database with cosine similarity
- **Scoring:** 40% semantic + 40% full-text + 20% graph bonus (if both)
- **Timeout:** 2 seconds max for unified search

## Sprint 5 Completed (2026-05-03)
- ✅ S5-1: Status workflow verification (BR-001 forward-only, BR-002 resolved_at auto-set, BR-003 resolution validation)
- ✅ S5-11: OpenAPI/Swagger documentation
  - Added `swaggo/swag` for Swagger generation
  - Swagger annotations added to all handlers (auth, incidents, skills, search)
  - Swagger UI served at `/api/docs/ui`
  - Swagger JSON at `/api/docs`
- ✅ S5-15: Unit tests for core business logic
  - incident_test.go: Status transitions, resolution validation, validation tests
  - auth_test.go: JWT generation/validation, password hashing, bcrypt cost, token expiry
  - skill_test.go: Validation, title uniqueness, BR-004/005/006 tests

## Next Steps
- Database migrations (use golang-migrate or similar)
- Integration tests with actual database
- Performance testing
- Rate limiting

## Dependencies Added (Sprint 5)
- `github.com/swaggo/swag v1.16.6` - Swagger generation
- `github.com/swaggo/files v1.0.1` - Swagger UI files

## Test Coverage
- Services package: 24.5% (business logic fully covered)
- Target: 80%+ for business logic (handlers/repositories need integration tests)

## Files Created/Modified (Sprint 5)
### New Files
- `docs/docs.go` - Generated Swagger documentation
- `docs/swagger.json` - Swagger JSON spec
- `docs/swagger.yaml` - Swagger YAML spec
- `internal/services/incident_test.go` - Incident service unit tests
- `internal/services/auth_test.go` - Auth service unit tests

### Modified Files
- `cmd/server/main.go` - Added Swagger UI serving, updated imports
- `internal/handlers/auth.go` - Added Swagger annotations, fixed ToUserResponse function
- `internal/handlers/incidents.go` - Added Swagger annotations
- `internal/handlers/skills.go` - Added Swagger annotations
- `internal/handlers/search.go` - Added Swagger annotations
- `internal/services/embedding_test.go` - Fixed Ollama test to skip properly
- `go.mod` - Added swag dependencies
- `go.sum` - Updated with new dependencies

## Memory Instructions
- MEMORY.md is an index file — keep it concise (under 200 lines). Lines after 200 are truncated.
- Store detailed memories in separate files within /home/rut/Project/incident-dashboard/.pi/agent-memory/backend-senior/ and link to them from MEMORY.md.
- Each memory file should use this frontmatter format:
  ```markdown
  ---
  name: <memory name>
  description: <one-line description>
  type: <user|feedback|project|reference>
  ---
  <memory content>
  ```
- Update or remove memories that become outdated. Check for existing memories before creating duplicates.
- You have Read, Write, and Edit tools available for managing memory files.