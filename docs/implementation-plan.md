# Incident Dashboard — Implementation Plan

**Version:** 1.0  
**Date:** 2026-05-02  
**Author:** Technical Lead  
**Status:** Draft  

---

## Table of Contents

1. [Overview](#1-overview)
2. [Project Structure](#2-project-structure)
3. [Sprint Breakdown](#3-sprint-breakdown)
4. [Detailed Task List](#4-detailed-task-list)
5. [API Endpoints](#5-api-endpoints)
6. [Component Implementation Order](#6-component-implementation-order)
7. [Environment Variables](#7-environment-variables)
8. [Definition of Done](#8-definition-of-done)
9. [Risks & Mitigations](#9-risks--mitigations)
10. [Open Questions for Dev Team](#10-open-questions-for-dev-team)

---

## 1. Overview

### 1.1 Project Summary

**Project Name:** Incident Dashboard  
**Type:** Internal DevOps Tool  
**Target Users:** 2-5 DevOps engineers  
**Core Objectives:**
1. **Fast Search First** — quickly find past incidents similar to current problems
2. **Knowledge Capture** — preserve tribal knowledge in reusable skills
3. **Analytics** — incident frequency, top affected services, recurring patterns

### 1.2 Technology Stack

| Layer | Technology | Version | Purpose |
|-------|------------|---------|---------|
| **Frontend** | Next.js | 14+ | React framework with App Router |
| **UI** | Tailwind CSS + shadcn/ui | 3+ | Styling and accessible components |
| **State** | Zustand + TanStack Query | Latest | Client state and server state |
| **Backend** | Go | 1.21+ | REST API server |
| **Router** | go-chi/chi | v5 | HTTP routing |
| **Database** | PostgreSQL | 16+ | Primary data store |
| **Vector DB** | Qdrant | Latest | Semantic search embeddings |
| **Embeddings** | OpenAI (prod) / Ollama (dev) | Latest | Text vectorization |
| **Container** | Docker Compose | Latest | Development & deployment |

### 1.3 Build Approach

**Total Duration:** 5 weeks (10 working days per week)  
**Sprint Structure:**
- **Sprint 1 (Week 1):** Foundation — scaffolding, DB, auth, UI shell
- **Sprint 2 (Week 2):** Core Incidents — CRUD, list, forms, detail view
- **Sprint 3 (Week 3):** Search — PostgreSQL full-text, Qdrant integration, unified search
- **Sprint 4 (Week 4):** Skills — CRUD, linking, AI suggestions, search
- **Sprint 5 (Week 5):** Polish — status workflow, empty states, error handling, dark mode

**Team Capacity Assumptions:**
- 2-5 engineers
- Parallelizable tasks for backend/frontend
- Critical path: DB schema → Backend APIs → Frontend integration

---

## 2. Project Structure

```
incident-dashboard/
├── frontend/                         # Next.js application
│   ├── src/
│   │   ├── app/                     # App Router pages
│   │   │   ├── (auth)/              # Auth pages (login, etc.)
│   │   │   │   └── login/
│   │   │   │       └── page.tsx
│   │   │   ├── (dashboard)/         # Protected dashboard pages
│   │   │   │   ├── incidents/
│   │   │   │   │   ├── page.tsx     # List view
│   │   │   │   │   ├── new/
│   │   │   │   │   │   └── page.tsx # Add form
│   │   │   │   │   └── [id]/
│   │   │   │   │       └── page.tsx # Detail view
│   │   │   │   └── skills/
│   │   │   │       ├── page.tsx     # Library
│   │   │   │       ├── new/
│   │   │   │       │   └── page.tsx
│   │   │   │       └── [id]/
│   │   │   │           └── page.tsx
│   │   │   ├── api/                 # Route handlers (if needed)
│   │   │   ├── layout.tsx
│   │   │   └── page.tsx
│   │   ├── components/
│   │   │   ├── ui/                  # shadcn/ui base components
│   │   │   ├── layout/              # Sidebar, Header, PageContainer
│   │   │   ├── incidents/           # Incident-specific components
│   │   │   ├── skills/              # Skill-specific components
│   │   │   └── search/              # Search components
│   │   ├── lib/
│   │   │   ├── api.ts               # API client
│   │   │   ├── utils.ts             # Utility functions
│   │   │   └── constants.ts         # App constants
│   │   ├── hooks/
│   │   │   ├── use-incidents.ts
│   │   │   ├── use-skills.ts
│   │   │   ├── use-search.ts
│   │   │   └── use-auth.ts
│   │   ├── types/
│   │   │   ├── incident.ts
│   │   │   ├── skill.ts
│   │   │   ├── user.ts
│   │   │   └── api.ts
│   │   └── styles/
│   │       └── globals.css
│   ├── public/
│   ├── package.json
│   ├── tailwind.config.ts
│   └── next.config.js
├── backend/                         # Go API server
│   ├── cmd/
│   │   └── server/
│   │       └── main.go              # Entry point
│   ├── internal/
│   │   ├── handlers/
│   │   │   ├── auth.go
│   │   │   ├── incidents.go
│   │   │   ├── skills.go
│   │   │   └── search.go
│   │   ├── services/
│   │   │   ├── auth.go
│   │   │   ├── incident.go
│   │   │   ├── skill.go
│   │   │   ├── search.go
│   │   │   └── embedding.go
│   │   ├── repositories/
│   │   │   ├── incident.go
│   │   │   ├── skill.go
│   │   │   ├── user.go
│   │   │   └── search.go
│   │   ├── models/
│   │   │   ├── incident.go
│   │   │   ├── skill.go
│   │   │   ├── user.go
│   │   │   └── response.go
│   │   ├── middleware/
│   │   │   ├── auth.go
│   │   │   ├── logging.go
│   │   │   └── error.go
│   │   └── config/
│   │       └── config.go
│   ├── migrations/
│   │   ├── 001_create_users.up.sql
│   │   ├── 001_create_users.down.sql
│   │   ├── 002_create_incidents.up.sql
│   │   ├── 002_create_incidents.down.sql
│   │   ├── 003_create_skills.up.sql
│   │   ├── 003_create_skills.down.sql
│   │   └── 004_create_incident_skills.up.sql
│   ├── go.mod
│   └── go.sum
├── docker-compose.yml
├── .env.example
└── README.md
```

---

## 3. Sprint Breakdown

### Sprint 1: Foundation (Week 1)

**Goal:** Project scaffolding, database schema, basic authentication, UI shell

| # | Task | Type | Estimated Time | Dependencies |
|---|------|------|---------------|--------------|
| S1-1 | Initialize Next.js project with TypeScript, Tailwind, shadcn/ui | Frontend | 2 hours | None |
| S1-2 | Initialize Go project with chi router and dependencies | Backend | 1 hour | None |
| S1-3 | Create Docker Compose with PostgreSQL and Qdrant services | DevOps | 2 hours | None |
| S1-4 | Write PostgreSQL migrations (users, incidents, skills, links) | Backend | 3 hours | None |
| S1-5 | Create backend config and environment variable handling | Backend | 1 hour | None |
| S1-6 | Implement user model and repository | Backend | 2 hours | S1-4 |
| S1-7 | Implement authentication endpoints (login, logout, me) | Backend | 4 hours | S1-6 |
| S1-8 | Create auth middleware (session validation) | Backend | 2 hours | S1-7 |
| S1-9 | Build Login page UI | Frontend | 4 hours | S1-1 |
| S1-10 | Build Sidebar component with navigation | Frontend | 4 hours | S1-1 |
| S1-11 | Build Header and PageContainer components | Frontend | 2 hours | S1-1 |
| S1-12 | Wire up frontend auth with login/logout | Frontend | 3 hours | S1-7, S1-9 |
| S1-13 | Add health check endpoint | Backend | 1 hour | S1-2 |
| S1-14 | Create initial docker-compose.prod.yml | DevOps | 2 hours | S1-3 |

**Total Estimated Hours:** ~37 hours  
**Critical Path:** S1-3 → S1-4 → S1-6 → S1-7 → S1-8 → S1-12

---

### Sprint 2: Core Incidents (Week 2)

**Goal:** Incident CRUD operations, list view, forms, detail view

| # | Task | Type | Estimated Time | Dependencies |
|---|------|------|---------------|--------------|
| S2-1 | Create incident model with validation | Backend | 2 hours | S1-4 |
| S2-2 | Create incident repository (CRUD) | Backend | 4 hours | S2-1 |
| S2-3 | Create incident service layer | Backend | 3 hours | S2-2 |
| S2-4 | Implement incident handlers (GET list, POST create, GET/:id, PUT, DELETE) | Backend | 5 hours | S2-3 |
| S2-5 | Add incident filtering (status, priority, service, tags, date) | Backend | 4 hours | S2-4 |
| S2-6 | Add pagination support to incident list | Backend | 2 hours | S2-5 |
| S2-7 | Create IncidentForm component with validation | Frontend | 6 hours | S1-10 |
| S2-8 | Create IncidentTable component with sorting | Frontend | 5 hours | S1-10 |
| S2-9 | Create IncidentDetail component | Frontend | 4 hours | S2-7 |
| S2-10 | Create StatusBadge and PriorityBadge components | Frontend | 2 hours | None |
| S2-11 | Create incident list page with filters and pagination | Frontend | 4 hours | S2-8 |
| S2-12 | Create incident add/edit page | Frontend | 3 hours | S2-7 |
| S2-13 | Create incident detail page | Frontend | 4 hours | S2-9 |
| S2-14 | Create TagInput component | Frontend | 3 hours | None |
| S2-15 | Create FilterPanel component | Frontend | 4 hours | None |

**Total Estimated Hours:** ~56 hours  
**Critical Path:** S2-1 → S2-2 → S2-3 → S2-4 → S2-7 → S2-11

---

### Sprint 3: Search (Week 3)

**Goal:** Full-text search, vector DB integration, unified search

| # | Task | Type | Estimated Time | Dependencies |
|---|------|------|---------------|--------------|
| S3-1 | Configure PostgreSQL TSVECTOR on incidents table | Backend | 3 hours | S1-4 |
| S3-2 | Implement full-text search repository method | Backend | 4 hours | S3-1 |
| S3-3 | Create embedding service interface (OpenAI/Ollama) | Backend | 4 hours | None |
| S3-4 | Implement Qdrant client and collection setup | Backend | 3 hours | None |
| S3-5 | Add embedding generation on incident create/update | Backend | 4 hours | S3-3, S3-4 |
| S3-6 | Implement semantic search repository method | Backend | 4 hours | S3-5 |
| S3-7 | Create unified search endpoint with result merging | Backend | 6 hours | S3-2, S3-6 |
| S3-8 | Create search-related endpoint (related incidents) | Backend | 3 hours | S3-6 |
| S3-9 | Create SearchModal component (Cmd+K) | Frontend | 8 hours | S1-10 |
| S3-10 | Create SearchResults component with tabs | Frontend | 6 hours | S3-9 |
| S3-11 | Create SearchResultItem component | Frontend | 4 hours | S3-9 |
| S3-12 | Create SearchFilters component | Frontend | 4 hours | S2-15 |
| S3-13 | Connect search UI to API | Frontend | 5 hours | S3-7, S3-9 |
| S3-14 | Add search debouncing and loading states | Frontend | 2 hours | S3-13 |

**Total Estimated Hours:** ~63 hours  
**Critical Path:** S3-1 → S3-2 → S3-5 → S3-6 → S3-7 → S3-9 → S3-13

---

### Sprint 4: Skills (Week 4)

**Goal:** Skills CRUD, incident-skill linking, AI suggestions

| # | Task | Type | Estimated Time | Dependencies |
|---|------|------|---------------|--------------|
| S4-1 | Create skill model with validation | Backend | 2 hours | S1-4 |
| S4-2 | Create skill repository (CRUD) | Backend | 4 hours | S4-1 |
| S4-3 | Create skill service layer | Backend | 3 hours | S4-2 |
| S4-4 | Implement skill handlers | Backend | 5 hours | S4-3 |
| S4-5 | Implement incident-skill linking endpoints | Backend | 4 hours | S4-4 |
| S4-6 | Create "create skill from incident" endpoint | Backend | 3 hours | S4-4 |
| S4-7 | Implement AI skill suggestion logic | Backend | 5 hours | S3-6 |
| S4-8 | Create SkillEditor component (markdown) | Frontend | 10 hours | S2-14 |
| S4-9 | Create SkillCard and SkillDetail components | Frontend | 5 hours | S1-10 |
| S4-10 | Create skill library page with search | Frontend | 4 hours | S4-8 |
| S4-11 | Create skill add/edit page | Frontend | 3 hours | S4-8 |
| S4-12 | Create skill detail page with linked incidents | Frontend | 4 hours | S4-9 |
| S4-13 | Create SkillSuggestion component | Frontend | 4 hours | S4-7 |
| S4-14 | Integrate skill suggestion into incident detail | Frontend | 3 hours | S4-13 |
| S4-15 | Add embedding for skills in Qdrant | Backend | 4 hours | S4-2 |

**Total Estimated Hours:** ~68 hours  
**Critical Path:** S4-1 → S4-2 → S4-3 → S4-4 → S4-8 → S4-10

---

### Sprint 5: Polish (Week 5)

**Goal:** Status workflow, empty states, error handling, dark mode, documentation

| # | Task | Type | Estimated Time | Dependencies |
|---|------|------|---------------|--------------|
| S5-1 | Implement status workflow (open → investigating → resolved) | Backend | 3 hours | S2-4 |
| S5-2 | Add resolution required prompt when resolving | Frontend | 4 hours | S5-1 |
| S5-3 | Create EmptyState component | Frontend | 3 hours | None |
| S5-4 | Create empty states for incidents and skills | Frontend | 4 hours | S5-3 |
| S5-5 | Implement toast notifications | Frontend | 3 hours | None |
| S5-6 | Add loading skeletons for all pages | Frontend | 5 hours | None |
| S5-7 | Create ConfirmDialog for delete actions | Frontend | 2 hours | None |
| S5-8 | Implement dark mode toggle and styles | Frontend | 6 hours | S1-11 |
| S5-9 | Add error boundaries and error pages | Frontend | 4 hours | None |
| S5-10 | Add Responsive design for tablet/mobile | Frontend | 6 hours | S2-8 |
| S5-11 | Write API documentation (OpenAPI/Swagger) | Backend | 4 hours | All BE |
| S5-12 | Create README with setup instructions | DevOps | 3 hours | All |
| S5-13 | Verify Docker Compose production config | DevOps | 2 hours | S1-14 |
| S5-14 | Final integration testing | All | 8 hours | All |
| S5-15 | Write unit tests for core business logic | Backend | 6 hours | All BE |

**Total Estimated Hours:** ~66 hours  
**Critical Path:** S5-1 → S5-2 → S5-14

---

## 4. Detailed Task List

### Backend Tasks by Category

#### Database & Migrations

| # | Task | Sprint | Time | Dependencies |
|---|------|--------|------|--------------|
| B-DB-01 | Create PostgreSQL migrations | S1 | 3h | None |
| B-DB-02 | Configure TSVECTOR indexes | S3 | 3h | S1 |
| B-DB-03 | Write seed data script (dev) | S1 | 2h | S1 |

#### Models & Repositories

| # | Task | Sprint | Time | Dependencies |
|---|------|--------|------|--------------|
| B-MR-01 | User model + repository | S1 | 2h | B-DB-01 |
| B-MR-02 | Incident model + repository | S2 | 6h | B-DB-01 |
| B-MR-03 | Skill model + repository | S4 | 6h | B-DB-01 |
| B-MR-04 | Search repository (full-text + semantic) | S3 | 8h | S3-1, S3-5 |

#### Services

| # | Task | Sprint | Time | Dependencies |
|---|------|--------|------|--------------|
| B-SVC-01 | Auth service | S1 | 2h | B-MR-01 |
| B-SVC-02 | Incident service | S2 | 3h | B-MR-02 |
| B-SVC-03 | Skill service | S4 | 3h | B-MR-03 |
| B-SVC-04 | Search service (orchestration) | S3 | 6h | B-MR-04 |
| B-SVC-05 | Embedding service | S3 | 4h | None |

#### Handlers

| # | Task | Sprint | Time | Dependencies |
|---|------|--------|------|--------------|
| B-HND-01 | Auth handlers (login/logout/me) | S1 | 4h | B-SVC-01 |
| B-HND-02 | Incident handlers (CRUD + filters) | S2 | 5h | B-SVC-02 |
| B-HND-03 | Skill handlers (CRUD + linking) | S4 | 5h | B-SVC-03 |
| B-HND-04 | Search handlers | S3 | 4h | B-SVC-04 |
| B-HND-05 | Health check handler | S1 | 1h | None |

#### Middleware

| # | Task | Sprint | Time | Dependencies |
|---|------|--------|------|--------------|
| B-MW-01 | Auth middleware | S1 | 2h | B-HND-01 |
| B-MW-02 | Logging middleware | S1 | 2h | None |
| B-MW-03 | Error handling middleware | S1 | 2h | None |

**Backend Total:** ~73 hours

---

### Frontend Tasks by Category

#### Layout Components

| # | Task | Sprint | Time | Dependencies |
|---|------|--------|------|--------------|
| F-LAY-01 | Sidebar with navigation | S1 | 4h | None |
| F-LAY-02 | Header component | S1 | 2h | None |
| F-LAY-03 | PageContainer | S1 | 1h | None |
| F-LAY-04 | Responsive adjustments | S5 | 6h | All |

#### Base Components (shadcn/ui customization)

| # | Task | Sprint | Time | Dependencies |
|---|------|--------|------|--------------|
| F-BASE-01 | Button (variants, sizes, states) | S1 | 2h | None |
| F-BASE-02 | Input with validation | S1 | 2h | None |
| F-BASE-03 | Select/Dropdown | S1 | 2h | None |
| F-BASE-04 | Badge variants | S2 | 2h | None |
| F-BASE-05 | Modal/Dialog | S1 | 2h | None |
| F-BASE-06 | Toast notifications | S5 | 3h | None |
| F-BASE-07 | Skeleton loading | S5 | 3h | None |

#### Custom Components

| # | Task | Sprint | Time | Dependencies |
|---|------|--------|------|--------------|
| F-CUS-01 | TagInput | S2 | 3h | F-BASE-02 |
| F-CUS-02 | FilterPanel | S2 | 4h | F-BASE-03 |
| F-CUS-03 | IncidentForm | S2 | 6h | F-CUS-01 |
| F-CUS-04 | IncidentTable | S2 | 5h | F-BASE-04 |
| F-CUS-05 | IncidentDetail | S2 | 4h | F-CUS-03 |
| F-CUS-06 | SearchModal (Cmd+K) | S3 | 8h | F-BASE-05 |
| F-CUS-07 | SearchResults | S3 | 6h | F-CUS-06 |
| F-CUS-08 | SearchResultItem | S3 | 4h | F-CUS-06 |
| F-CUS-09 | SkillEditor (markdown) | S4 | 10h | F-BASE-02 |
| F-CUS-10 | SkillCard | S4 | 3h | F-BASE-04 |
| F-CUS-11 | SkillDetail | S4 | 4h | F-CUS-10 |
| F-CUS-12 | SkillSuggestion | S4 | 4h | F-BASE-05 |
| F-CUS-13 | EmptyState | S5 | 3h | None |
| F-CUS-14 | ConfirmDialog | S5 | 2h | F-BASE-05 |

#### Pages

| # | Task | Sprint | Time | Dependencies |
|---|------|--------|------|--------------|
| F-PAGE-01 | Login page | S1 | 4h | F-BASE-01, F-BASE-02 |
| F-PAGE-02 | Incident list page | S2 | 4h | F-CUS-02, F-CUS-04 |
| F-PAGE-03 | Incident add/edit page | S2 | 3h | F-CUS-03 |
| F-PAGE-04 | Incident detail page | S2 | 4h | F-CUS-05, F-CUS-12 |
| F-PAGE-05 | Skill library page | S4 | 4h | F-CUS-10 |
| F-PAGE-06 | Skill add/edit page | S4 | 3h | F-CUS-09 |
| F-PAGE-07 | Skill detail page | S4 | 4h | F-CUS-11 |
| F-PAGE-08 | Search results page | S3 | 4h | F-CUS-07 |

#### State & API

| # | Task | Sprint | Time | Dependencies |
|---|------|--------|------|--------------|
| F-STATE-01 | API client setup | S1 | 2h | None |
| F-STATE-02 | Auth context/hooks | S1 | 3h | F-PAGE-01 |
| F-STATE-03 | Incident data hooks | S2 | 4h | F-PAGE-02 |
| F-STATE-04 | Skill data hooks | S4 | 4h | F-PAGE-05 |
| F-STATE-05 | Search hooks | S3 | 4h | F-PAGE-08 |

**Frontend Total:** ~116 hours

---

### DevOps/Infrastructure Tasks

| # | Task | Sprint | Time | Dependencies |
|---|------|--------|------|--------------|
| D-OPS-01 | Docker Compose (dev) | S1 | 2h | None |
| D-OPS-02 | Docker Compose (prod) | S1 | 2h | D-OPS-01 |
| D-OPS-03 | Qdrant setup and collection config | S3 | 2h | D-OPS-01 |
| D-OPS-04 | Migration runner script | S1 | 1h | B-DB-01 |
| D-OPS-05 | Health check script | S1 | 1h | B-HND-05 |
| D-OPS-06 | Backup script (PostgreSQL + Qdrant) | S5 | 3h | D-OPS-01 |
| D-OPS-07 | README and documentation | S5 | 3h | All |

**DevOps Total:** ~14 hours

---

## 5. API Endpoints

### Authentication Endpoints

| Method | Endpoint | Status | Description |
|--------|----------|--------|-------------|
| GET | `/api/health` | ✅ Todo | Health check endpoint |
| POST | `/api/auth/login` | ⬜ Todo | Login with username/password |
| POST | `/api/auth/logout` | ⬜ Todo | Logout and clear session |
| GET | `/api/auth/me` | ⬜ Todo | Get current user info |

### Incident Endpoints

| Method | Endpoint | Status | Description |
|--------|----------|--------|-------------|
| GET | `/api/incidents` | ⬜ Todo | List incidents (paginated, filterable) |
| POST | `/api/incidents` | ⬜ Todo | Create new incident |
| GET | `/api/incidents/:id` | ⬜ Todo | Get incident by ID |
| PUT | `/api/incidents/:id` | ⬜ Todo | Update incident |
| DELETE | `/api/incidents/:id` | ⬜ Todo | Delete incident |
| POST | `/api/incidents/:id/skills` | ⬜ Todo | Link skill to incident |
| DELETE | `/api/incidents/:id/skills/:skillId` | ⬜ Todo | Unlink skill from incident |

### Search Endpoints

| Method | Endpoint | Status | Description |
|--------|----------|--------|-------------|
| GET | `/api/search` | ⬜ Todo | Unified search (full-text + semantic) |
| GET | `/api/search/fulltext?q=` | ⬜ Todo | Full-text search only |
| GET | `/api/search/semantic?q=` | ⬜ Todo | Semantic search only |
| GET | `/api/search/skills` | ⬜ Todo | Search skills |
| GET | `/api/search/related/:id` | ⬜ Todo | Find related incidents |

### Skill Endpoints

| Method | Endpoint | Status | Description |
|--------|----------|--------|-------------|
| GET | `/api/skills` | ⬜ Todo | List all skills |
| POST | `/api/skills` | ⬜ Todo | Create new skill |
| GET | `/api/skills/:id` | ⬜ Todo | Get skill by ID |
| PUT | `/api/skills/:id` | ⬜ Todo | Update skill |
| DELETE | `/api/skills/:id` | ⬜ Todo | Delete skill |
| POST | `/api/skills/from-incident/:id` | ⬜ Todo | Create skill from incident |
| GET | `/api/skills/:id/incidents` | ⬜ Todo | Get incidents linked to skill |

---

## 6. Component Implementation Order

### Phase 1: Core Layout (Week 1)

| # | Component | Priority | Sprint | Notes |
|---|-----------|----------|--------|-------|
| 1 | Sidebar | P0 | S1 | Navigation, collapsible |
| 2 | Header | P0 | S1 | Page context, search bar |
| 3 | PageContainer | P0 | S1 | Consistent layout wrapper |
| 4 | Button | P0 | S1 | Base component (variants: primary, secondary, ghost, destructive) |
| 5 | Input | P0 | S1 | Base component with validation |
| 6 | Modal | P1 | S1 | Base component for dialogs |
| 7 | LoginPage | P0 | S1 | Auth entry point |

### Phase 2: Incident Management (Week 2)

| # | Component | Priority | Sprint | Notes |
|---|-----------|----------|--------|-------|
| 8 | StatusBadge | P0 | S2 | open, investigating, resolved |
| 9 | PriorityBadge | P0 | S2 | urgent, normal |
| 10 | TagInput | P0 | S2 | Multi-value tag input |
| 11 | FilterPanel | P1 | S2 | Collapsible filters |
| 12 | IncidentForm | P0 | S2 | Create/edit with validation |
| 13 | IncidentTable | P0 | S2 | List with sorting |
| 14 | Pagination | P0 | S2 | Page navigation |
| 15 | IncidentListPage | P0 | S2 | Main incident view |
| 16 | IncidentAddPage | P0 | S2 | Create new incident |
| 17 | IncidentDetail | P1 | S2 | Full incident view |
| 18 | IncidentDetailPage | P0 | S2 | Detail page with related |
| 19 | ConfirmDialog | P1 | S2 | Delete confirmation |

### Phase 3: Search (Week 3)

| # | Component | Priority | Sprint | Notes |
|---|-----------|----------|--------|-------|
| 20 | SearchModal | P0 | S3 | Command palette (Cmd+K) |
| 21 | SearchResultItem | P0 | S3 | Result card with similarity |
| 22 | SearchResults | P0 | S3 | Categorized results |
| 23 | SearchFilters | P1 | S3 | Service, date, tags |
| 24 | SearchPage | P1 | S3 | Full search results page |

### Phase 4: Skills (Week 4)

| # | Component | Priority | Sprint | Notes |
|---|-----------|----------|--------|-------|
| 25 | SkillEditor | P0 | S4 | Markdown with preview |
| 26 | SkillCard | P0 | S4 | Grid/list display |
| 27 | SkillDetail | P1 | S4 | Full skill view |
| 28 | SkillSuggestion | P1 | S4 | AI prompt banner |
| 29 | LinkedSkills | P1 | S4 | Linked skills display |
| 30 | SkillLibraryPage | P0 | S4 | Browse all skills |
| 31 | SkillAddPage | P0 | S4 | Create/edit skill |
| 32 | SkillDetailPage | P0 | S4 | Skill detail view |

### Phase 5: Polish (Week 5)

| # | Component | Priority | Sprint | Notes |
|---|-----------|----------|--------|-------|
| 33 | EmptyState | P0 | S5 | No data placeholders |
| 34 | Toast | P0 | S5 | Notifications |
| 35 | Skeleton | P1 | S5 | Loading placeholders |
| 36 | Dark mode | P2 | S5 | Theme toggle |

---

## 7. Environment Variables

### Frontend (.env.local)

```bash
# API Configuration
NEXT_PUBLIC_API_URL=http://localhost:8080
NEXT_PUBLIC_APP_URL=http://localhost:3000

# Feature Flags
NEXT_PUBLIC_DARK_MODE_DEFAULT=false
```

### Backend (.env)

```bash
# Server
PORT=8080
HOST=0.0.0.0

# Database
DATABASE_URL=postgres://postgres:password@localhost:5432/incidents?sslmode=disable
DATABASE_MAX_CONNECTIONS=25

# Vector Database
QDRANT_URL=http://localhost:6333
QDRANT_COLLECTION_INCIDENTS=incidents
QDRANT_COLLECTION_SKILLS=skills

# Authentication
SESSION_SECRET=your-super-secret-session-key-change-in-production

# Embedding Provider (openai | ollama)
EMBEDDING_PROVIDER=openai

# OpenAI (if using openai)
OPENAI_API_KEY=sk-...
OPENAI_EMBEDDING_MODEL=text-embedding-3-small

# Ollama (if using local)
OLLAMA_URL=http://localhost:11434
OLLAMA_EMBEDDING_MODEL=nomic-embed-text

# CORS
CORS_ORIGIN=http://localhost:3000

# Logging
LOG_LEVEL=debug
```

### Docker Compose Template

```yaml
# docker-compose.yml
services:
  frontend:
    build: ./frontend
    ports:
      - "3000:3000"
    environment:
      - NEXT_PUBLIC_API_URL=http://backend:8080
    depends_on:
      - backend

  backend:
    build: ./backend
    ports:
      - "8080:8080"
    environment:
      - DATABASE_URL=postgres://postgres:password@db:5432/incidents
      - QDRANT_URL=http://qdrant:6333
      - SESSION_SECRET=${SESSION_SECRET}
      - EMBEDDING_PROVIDER=${EMBEDDING_PROVIDER}
      - OPENAI_API_KEY=${OPENAI_API_KEY}
    depends_on:
      - db
      - qdrant

  db:
    image: postgres:16-alpine
    environment:
      - POSTGRES_PASSWORD=password
      - POSTGRES_DB=incidents
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./backend/migrations:/migrations
    ports:
      - "5432:5432"

  qdrant:
    image: qdrant/qdrant
    ports:
      - "6333:6333"
      - "6334:6334"
    volumes:
      - qdrant_data:/qdrant/storage

volumes:
  postgres_data:
  qdrant_data:
```

---

## 8. Definition of Done

### General Criteria

A task is considered **DONE** when all of the following are true:

- [ ] Code implemented and follows project style guide
- [ ] TypeScript types/Go structs defined for all data structures
- [ ] API endpoint returns correct HTTP status codes
- [ ] Validation handles all edge cases (empty values, max lengths, invalid formats)
- [ ] Error responses follow the standard format:
  ```json
  {
    "error": {
      "code": "ERROR_CODE",
      "message": "Human-readable message",
      "details": []
    }
  }
  ```

### Backend Criteria

- [ ] Handler function has unit tests (minimum 80% coverage for business logic)
- [ ] Repository uses parameterized queries (no SQL injection)
- [ ] Service layer handles business rules and validation
- [ ] Middleware chain handles auth, logging, errors correctly
- [ ] Health check endpoint responds with status of all dependencies
- [ ] Database migrations are reversible (up/down)

### Frontend Criteria

- [ ] Component renders correctly for all defined states (default, hover, loading, error, empty)
- [ ] Form validation displays inline error messages
- [ ] Loading states show skeleton/spinner appropriately
- [ ] Error states show user-friendly messages with retry options
- [ ] Empty states show helpful guidance with CTAs
- [ ] Responsive design works on mobile (< 768px), tablet (768-1024px), desktop (> 1024px)
- [ ] Dark mode support where applicable (follows design spec colors)
- [ ] Keyboard navigation works (Tab, Enter, Escape)
- [ ] Screen reader accessible (aria-labels, role attributes)

### API Contract Criteria

- [ ] Request/response schemas match OpenAPI specification
- [ ] TypeScript types generated from API responses
- [ ] Backend and frontend teams aligned on contracts

### Integration Criteria

- [ ] Frontend can successfully call all backend endpoints
- [ ] Data persists correctly across page reloads
- [ ] Search returns relevant results within 2 seconds
- [ ] No console errors in production build

---

## 9. Risks & Mitigations

### Technical Risks

| Risk | Impact | Probability | Mitigation |
|------|--------|-------------|------------|
| **Embedding latency** | Medium | High | Async processing with background worker; cache frequent queries |
| **Search complexity** | Medium | Medium | Start with full-text + semantic; add graph search later (Phase 1.5) |
| **Qdrant sync issues** | Medium | Medium | Soft deletes with reconciliation job; fallback to PostgreSQL-only search |
| **OpenAI API issues** | High | Low | Abstract embedding interface; support Ollama as fallback |
| **Performance under load** | Medium | Low | Parallel search execution with timeout; limit result sets |
| **API contract drift** | Low | Medium | OpenAPI spec + TypeScript types; contract testing |

### Schedule Risks

| Risk | Impact | Probability | Mitigation |
|------|--------|-------------|------------|
| **Week 3 (Search) overrun** | High | Medium | Buffer 2 days; scope graph search to Phase 1.5 |
| **Qdrant setup complexity** | Medium | Medium | Spike in Week 1 to verify; use official Docker image |
| **shadcn/ui customization** | Low | Low | Start with base components; customize incrementally |

### Team Risks

| Risk | Impact | Probability | Mitigation |
|------|--------|-------------|------------|
| **Knowledge gap (Go)** | Medium | Medium | Pair programming; documented code patterns |
| **Knowledge gap (Next.js App Router)** | Low | Low | Existing experience assumed; spike if needed |
| **Parallel task coordination** | Low | Low | Weekly sync; clear ownership of components |
| **Role management complexity** | Low | Medium | MVP includes basic role management — admin panel assigns roles |

**Note:** Added role management as MVP scope (Q1 decision). Admin assigns roles to users via admin panel. Default role is "none" (no permissions).

---

## 10. Open Questions for Dev Team

*(All questions answered — updated based on stakeholder decisions)*

### Authentication & Users

- [x] **Q1:** **Google OAuth with role management**. Default role is "none" (no permissions until admin assigns). Admin sets roles from admin panel.
- [x] **Q2:** No "forgot password" flow needed. Google OAuth handles authentication.

### Embedding & Search

- [x] **Q3:** Embedding provider configurable via `EMBEDDING_PROVIDER` env var. User decides OpenAI or Ollama.
- [x] **Q4:** Embedding model configurable via `OLLAMA_MODEL` env var. User can set their preferred model.
- [x] **Q5:** In-memory caching for search results. No Redis needed.

### Development Setup

- [x] **Q6:** All services run via Docker Compose. No native development required.
- [x] **Q7:** Single shared `.env` file for all services (mounted in docker-compose.yml).
- [x] **Q8:** No specific IDE setup required. Developer discretion.

### CI/CD

- [x] **Q9:** Git workflow: **Develop + feature branches** (GitHub Flow). Main branch is stable, develop branch for integration.
- [x] **Q10:** CI pipeline: **Unit tests only** on PR.
- [x] **Q11:** Deployment: **Docker Compose first** (single server). Kubernetes for future scale.

### Database

- [x] **Q12:** Seed data included for development. Mock data can be removed easily (isolated in migrations).
- [x] **Q13:** Database migrations run **automatically on startup**.

### UI/UX

- [x] **Q14:** Dark/Light mode **toggleable**. User preference saved in localStorage.
- [x] **Q15:** Skeleton loading on **all pages**.

### Documentation

- [x] **Q16:** API documentation: **Swagger UI embedded** in the application at `/api/docs`.
- [x] **Q17:** Architecture Decision Records (ADRs): **Not needed for MVP**. Document decisions inline in code comments if needed.

### Testing

- [x] **Q18:** Testing coverage target: **90%** for business logic.
- [x] **Q19:** E2E tests: **Playwright**.

---

## Appendix A: Sprint Summary

| Sprint | Week | Focus | Key Deliverables | Est. Hours |
|--------|------|-------|------------------|------------|
| 1 | 1 | Foundation | Project scaffold, DB schema, auth, UI shell | 37h |
| 2 | 2 | Core Incidents | CRUD, list, forms, detail view | 56h |
| 3 | 3 | Search | Full-text, vector DB, unified search | 63h |
| 4 | 4 | Skills | CRUD, linking, AI suggestions | 68h |
| 5 | 5 | Polish | Status workflow, empty states, dark mode, docs | 66h |
| **Total** | **5 weeks** | **—** | **MVP** | **290h** |

## Appendix B: Resource Planning

**Team Size:** 2-5 engineers  
**Parallelization Opportunities:**
- Backend: Auth, Incidents, Skills, Search can be developed somewhat in parallel after schema
- Frontend: Layout components (S1) → Incident features (S2) → Search (S3) → Skills (S4)
- DevOps: Docker setup (S1) → Integration (S3-S4) → Production (S5)

**Critical Path (Single Thread):**
```
S1-3 (Docker) → S1-4 (Migrations) → S2-1 to S2-4 (Incident CRUD) → S3-7 (Unified Search) → S5-14 (Integration)
```

---

**Document Approval**

| Role | Name | Date | Signature |
|------|------|------|-----------|
| Technical Lead | Rut | 2026-05-02 | _______________ |
| Backend Lead | (Pending) | — | _______________ |
| Frontend Lead | (Pending) | — | _______________ |
| DevOps Lead | (Pending) | — | _______________ |

---

*End of Implementation Plan*
