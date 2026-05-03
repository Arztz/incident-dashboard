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
- **Sprint 4 Skills CRUD implemented**

## Architecture
```
cmd/server/main.go           → Entry point, wires components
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
│   ├── incident.go         → Incident business logic, status transitions
│   ├── skill.go            → Skills business logic (NEW)
│   └── embedding.go        → Text-to-vector conversion (OpenAI/Ollama)
├── handlers/
│   ├── auth.go             → Login, Register, Me, Logout endpoints
│   ├── incidents.go        → Incident CRUD HTTP handlers
│   ├── skills.go           → Skills CRUD HTTP handlers (NEW)
│   └── search.go           → Unified search and related incidents endpoints
└── middleware/
    ├── auth.go              → JWT auth middleware, optional auth, role guards
    └── logging.go           → Request logging middleware
```

## API Endpoints (Implemented)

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

### Skills (NEW - Sprint 4)
| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| GET | `/api/skills` | Yes | List skills with pagination/filters |
| POST | `/api/skills` | Yes | Create new skill |
| GET | `/api/skills/:id` | Yes | Get skill by ID |
| PUT | `/api/skills/:id` | Yes | Update skill |
| DELETE | `/api/skills/:id` | Yes | Delete skill |
| GET | `/api/skills/:id/incidents` | Yes | Get incidents linked to skill |
| POST | `/api/skills/from-incident/:id` | Yes | Create skill from resolved incident |

### Search (Sprint 3)
| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| GET | `/api/search` | Yes | Unified search (full-text + semantic) |
| GET | `/api/search/related/:id` | Yes | Find similar incidents |
| GET | `/api/search/suggestions` | Yes | Auto-complete suggestions |
| GET | `/api/search/stats` | Yes | Search index statistics |

## Business Rules Implemented
- **BR-001:** Status transitions open → investigating → resolved (forward only)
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
- **Status Values:** open, investigating, resolved
- **Priority Values:** urgent, normal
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

## Dependencies
- `github.com/go-chi/chi/v5` - HTTP router
- `github.com/go-chi/cors` - CORS middleware
- `github.com/golang-jwt/jwt/v5` - JWT handling
- `github.com/google/uuid` - UUID generation
- `github.com/joho/godotenv` - Env file loading
- `github.com/lib/pq` - PostgreSQL driver
- `github.com/qdrant/go-client` - Qdrant vector database client
- `golang.org/x/crypto` - bcrypt password hashing

## Sprint 4 Completed (2026-05-03)
- ✅ S4-1: Create skill model validation (EXISTS from Sprint 3)
- ✅ S4-2: Create skill repository
- ✅ S4-3: Create skill service
- ✅ S4-4: Implement skill handlers
- ✅ S4-5: Incident-skill linking (part of S4-2)
- ✅ S4-6: Create skill from incident
- ✅ S4-7: AI skill suggestion logic (embedding async generation)

## Next Steps
- Add database migrations
- Integration tests
- Performance testing
- API documentation (OpenAPI/Swagger)

## Files Created/Modified (Sprint 4)
### New Files
- `internal/repositories/skill.go` - Skills CRUD with full-text search
- `internal/services/skill.go` - Skills business logic layer
- `internal/handlers/skills.go` - Skills HTTP handlers
- `internal/services/skill_test.go` - Unit tests for skill service

### Modified Files
- `cmd/server/main.go` - Wired up skill repository, service, handler and routes