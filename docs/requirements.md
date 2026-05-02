# Incident Dashboard — Requirements Document

**Version:** 1.1  
**Date:** 2026-05-02  
**Author:** Rut (DevOps Engineer)  
**Status:** Final

---

## Table of Contents

1. [Overview](#1-overview)
2. [User Stories](#2-user-stories)
3. [Data Models](#3-data-models)
4. [Functional Requirements](#4-functional-requirements)
5. [Non-Functional Requirements](#5-non-functional-requirements)
6. [Technical Architecture](#6-technical-architecture)
7. [Phase 2 Features](#7-phase-2-features)
8. [Open Questions](#8-open-questions)
9. [Acceptance Criteria](#9-acceptance-criteria)
10. [UI/Navigation Structure](#10-uinavigation-structure)
11. [Appendix A: Wireframe Descriptions](#appendix-a-wireframe-descriptions)

---

## 1. Overview

**Project Name:** Incident Dashboard  
**Project Type:** Internal DevOps Tool  
**Target Users:** Small team of 2-5 engineers  

### 1.1 Problem Statement

As a DevOps engineer, the user needs to track, search, and learn from incidents across Kubernetes, databases, Kafka, and other services. The goal is to build a personal knowledge base from solved incidents, avoid repeating mistakes, and create reusable skill documentation.

### 1.2 Core Objectives

1. **Fast Search First** — quickly find past incidents similar to current problems
2. **Knowledge Capture** — preserve tribal knowledge (how we solved X, who knows Y)
3. **Analytics** — incident frequency, top affected services, recurring patterns, team workload

### 1.3 Out of Scope (v1)

- External integrations (Kubernetes API, Slack, PagerDuty, Grafana)
- Complex authentication/authorization (simple login only)
- iFrame panel embedding (Phase 2)
- Advanced dashboard charts (Phase 2)
- Cloud sync/share features

---

## 2. User Stories

### 2.1 Core Incidents

| ID | As a... | I want to... | So that... |
|----|---------|--------------|------------|
| INC-001 | DevOps Engineer | Add a new incident with timestamp, service, tags, title, and description | I can document what happened quickly (under 5 minutes) |
| INC-002 | DevOps Engineer | List all incidents with pagination | I can browse the incident history |
| INC-003 | DevOps Engineer | Delete an incident (with confirmation) | I can remove incorrectly logged incidents |
| INC-004 | DevOps Engineer | Search incidents by keyword, symptom, or service | I can find relevant past incidents fast |
| INC-005 | DevOps Engineer | See similarity scores and related incidents in search results | I can discover connected problems |

### 2.2 Skills

| ID | As a... | I want to... | So that... |
|----|---------|--------------|------------|
| SKL-001 | DevOps Engineer | Create a skill.md from a solved incident | I can document reusable solutions |
| SKL-002 | DevOps Engineer | Link skills to related incidents | I can track which incidents use which skills |
| SKL-003 | DevOps Engineer | Browse my skill library | I can reference solutions manually |
| SKL-004 | DevOps Engineer | Get AI suggestions when a pattern matches existing skills | I can be prompted to create skills |

### 2.3 Search Capabilities

| ID | As a... | I want to search by... | Using... |
|----|---------|------------------------|----------|
| SCH-001 | DevOps Engineer | Keywords and exact text | Full-text search (PostgreSQL TSVECTOR) |
| SCH-002 | DevOps Engineer | Similar descriptions | Semantic/AI search (vector embeddings) |
| SCH-003 | DevOps Engineer | Connected entities (service, tag, cluster) | Graph-based traversal |

### 2.4 Dashboard (Future Phases)

| ID | As a... | I want to... | Status |
|----|---------|--------------|--------|
| DSH-001 | DevOps Engineer | View incident frequency over time | Phase 2 |
| DSH-002 | DevOps Engineer | See top affected services | Phase 2 |
| DSH-003 | DevOps Engineer | Identify recurring incidents | Phase 2 |
| DSH-004 | DevOps Engineer | Track team workload | Phase 2 |

### 2.5 Embedding (Future Phases)

| ID | As a... | I want to... | Status |
|----|---------|--------------|--------|
| EMB-001 | DevOps Engineer | Add external websites as iFrame panels | Phase 2 |
| EMB-002 | DevOps Engineer | Configure panel URLs | Phase 2 |

---

## 3. Data Models

### 3.1 Incident

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| id | UUID | Yes | Primary key |
| created_at | TIMESTAMP | Yes | When incident was created |
| updated_at | TIMESTAMP | Yes | Last modification |
| title | VARCHAR(255) | Yes | Short summary |
| description | TEXT | Yes | What was observed (symptoms) |
| timestamp | TIMESTAMP | Yes | When incident started |
| resolved_at | TIMESTAMP | No | When incident was resolved |
| service | VARCHAR(100) | Yes | Affected service/component |
| location_type | ENUM | No | "kubernetes" or "database" — determines which location fields apply |
| cluster | VARCHAR(100) | No | Cluster name (for k8s incidents) |
| namespace | VARCHAR(100) | No | Kubernetes namespace (for k8s incidents) |
| project | VARCHAR(100) | No | Project name (for DB/non-k8s incidents) |
| tags | TEXT[] | Yes | Array of tags for filtering |
| priority | ENUM | Yes | urgent, normal — quick indicator for fast resolution need |
| status | ENUM | Yes | open, investigating, resolved — incident lifecycle status |
| severity | ENUM | No | critical, high, medium, low — detailed classification |
| root_cause | TEXT | No | What caused it |
| resolution | TEXT | No | How it was fixed |
| created_by | UUID | Yes | User who created it |

### 3.2 Skill

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| id | UUID | Yes | Primary key |
| created_at | TIMESTAMP | Yes | When skill was created |
| updated_at | TIMESTAMP | Yes | Last modification |
| title | VARCHAR(255) | Yes | Skill title |
| content | TEXT | Yes | Markdown content (Problem, Symptoms, Cause, Fix) |
| created_by | UUID | Yes | User who created it |

### 3.3 IncidentSkill (Link Table)

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| incident_id | UUID | Yes | Foreign key to Incident |
| skill_id | UUID | Yes | Foreign key to Skill |

### 3.4 User

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| id | UUID | Yes | Primary key |
| username | VARCHAR(100) | Yes | Unique username |
| password_hash | VARCHAR(255) | Yes | Hashed password |
| created_at | TIMESTAMP | Yes | Account creation date |

---

## 4. Functional Requirements

### 4.1 Incident Management

#### 4.1.1 Add Incident

**FR-INC-001:** User can create a new incident with the following required fields:
- Timestamp (default: now)
- Service/Component
- Tags (comma-separated, converted to array)
- Title
- Description

**FR-INC-002:** User can optionally provide:
- Resolved timestamp
- Cluster
- Namespace
- Severity
- Root cause
- Resolution

**FR-INC-003:** Form completion should take 2-5 minutes maximum.

**FR-INC-004:** System generates UUID and timestamps automatically.

#### 4.1.2 List Incidents

**FR-INC-005:** Display incidents in a table/list view with columns:
- Title
- Timestamp
- Status
- Priority
- Service
- Tags
- Severity (if set)

**FR-INC-006:** Support pagination (default: 20 per page).

**FR-INC-007:** Sort by timestamp descending (newest first).

**FR-INC-008:** Filter by status (open/investigating/resolved), priority, service, tags, date range.

#### 4.1.3 Update Incident Status

**FR-INC-009:** User can update incident status: open → investigating → resolved.


**FR-INC-010:** When status changes to "resolved", prompt to fill resolution field.

**FR-INC-011:** Resolved_at is auto-set when status becomes "resolved".

#### 4.1.4 Delete Incident

**FR-INC-012:** User must confirm before deletion.

**FR-INC-013:** Deleting an incident also removes its links to skills.

#### 4.1.5 View Incident Detail

**FR-INC-014:** Display full incident details on a detail page.


**FR-INC-015:** Show linked skills (if any).

**FR-INC-016:** Show related incidents (semantic similarity).

### 4.2 Search

#### 4.2.1 Full-Text Search

**FR-SCH-001:** Support keyword search across title, description, root_cause, resolution fields.

**FR-SCH-002:** Use PostgreSQL TSVECTOR for indexing and search.

**FR-SCH-003:** Support partial matching and stemming.

#### 4.2.2 Semantic Search

**FR-SCH-004:** User can enter a natural language description.

**FR-SCH-005:** System finds incidents with similar descriptions using vector embeddings.

**FR-SCH-006:** Use dedicated vector database (Qdrant or Weaviate) for storage and search.

**FR-SCH-007:** Return top N similar incidents with similarity scores.

#### 4.2.3 Graph Search

**FR-SCH-008:** Allow querying incidents by connected entities:
- Same service
- Same tags
- Same cluster
- Recursive connections (incident → skill → other incidents)

**FR-SCH-009:** Use PostgreSQL with recursive CTEs or ltree extension.

#### 4.2.4 Search Results

**FR-SCH-010:** Display results with:
- Title
- First 100 characters of description
- Timestamp
- Tags
- Similarity score (for semantic search)
- Related incidents count

**FR-SCH-011:** Allow filtering by service, tag, date range.


**FR-SCH-012:** Search is **unified** — single search bar runs full-text, semantic, and graph search simultaneously, merges and ranks results by combined relevance.

### 4.3 Skills

#### 4.3.1 Create Skill

**FR-SKL-001:** User can create skill.md content using a Markdown editor.

**FR-SKL-002:** System provides a **flexible template** with suggested sections (not enforced):
```markdown
# [Title]

[Free-form content: Problem, Symptoms, Root Cause, Resolution, Notes]

Tags: [tag1, tag2]
Related Services: [service1, service2]
```

**FR-SKL-003:** Skills are stored as markdown content in the database (TEXT field).

**FR-SKL-004:** Skills can also be imported from existing .md files.

#### 4.3.2 Link Skill to Incident

**FR-SKL-004:** User can link an existing skill to an incident.

**FR-SKL-005:** User can create a new skill from an incident's resolution.

**FR-SKL-006:** Link operation is manual trigger (user clicks "Create Skill" or "Link Skill").

#### 4.3.3 AI Suggestions

**FR-SKL-007:** When an incident is resolved (resolved_at is set), system suggests creating a skill if:
- Incident's **resolution field is non-empty** AND has detailed content (minimum 50 characters)
- No existing skill semantically matches this incident (vector similarity < 0.85)

**FR-SKL-008:** Suggestion appears as a notification/prompt, not automatic — user decides whether to create a skill.

**FR-SKL-009:** **Do NOT use severity for AI suggestions** — severity is for display/filtering only, not for triggering recommendations.

#### 4.3.5 Search Skills

**FR-SKL-012:** User can search skills using full-text search across title and content.

**FR-SKL-013:** User can search skills using semantic search (natural language query).

**FR-SKL-014:** Search results show title, first 100 characters, tags.

### 4.4 Authentication

**FR-AUTH-001:** Simple login with username/password.

**FR-AUTH-002:** No complex roles (all users can do everything).

**FR-AUTH-003:** Session-based authentication (cookie).

**FR-AUTH-004:** Passwords stored as hashes (bcrypt).

---

## 5. Non-Functional Requirements

### 5.1 Performance

- Search results return within 2 seconds
- Page load under 1 second for cached content
- Support 10,000+ incidents without degradation

### 5.2 Security

- Passwords hashed with bcrypt
- SQL injection prevention (parameterized queries)
- XSS prevention (sanitized user input)

### 5.3 Deployment

- Docker Compose for development and production
- Single docker-compose.yml with all services
- Environment variables for configuration

### 5.4 Maintainability

- Go backend with clear structure (handlers, services, models)
- Next.js with App Router and TypeScript
- PostgreSQL migrations via migrate tool
- Vector DB indexes managed via API

---

## 6. Technical Architecture

### 6.1 System Components

```
┌─────────────────────────────────────────────────────────────┐
│                      Next.js Frontend                        │
│  - Incident CRUD UI                                         │
│  - Search interface                                         │
│  - Skill management                                         │
│  - Dashboard (Phase 2)                                      │
│  - iFrame embedding (Phase 2)                               │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                        Go API Backend                        │
│  - REST API                                                 │
│  - Business logic                                           │
│  - Search orchestration                                     │
└─────────────────────────────────────────────────────────────┘
          │              │              │
          ▼              ▼              ▼
    ┌──────────┐  ┌──────────┐  ┌──────────┐
    │PostgreSQL│  │ Qdrant/  │  │  File    │
    │  (main)  │  │ Weaviate │  │  Store   │
    │ - incidents│ │ (vector) │  │ - skills │
    │ - users  │  │ - embed  │  │          │
    │ - links  │  │   dbs    │  │          │
    └──────────┘  └──────────┘  └──────────┘
```

### 6.2 API Endpoints

#### Authentication
- `POST /api/auth/login` — Login
- `POST /api/auth/logout` — Logout
- `GET /api/auth/me` — Current user

#### Incidents
- `GET /api/incidents` — List incidents (paginated)
- `POST /api/incidents` — Create incident
- `GET /api/incidents/:id` — Get incident detail
- `PUT /api/incidents/:id` — Update incident
- `DELETE /api/incidents/:id` — Delete incident

#### Search
- `GET /api/search` — Unified search (full-text, semantic, graph)
- `GET /api/search/fulltext?q=` — Full-text search
- `GET /api/search/semantic?q=` — Semantic search
- `GET /api/search/skills` — Search skills (full-text + semantic)
- `GET /api/search/related/:id` — Find related incidents

#### Skills
- `GET /api/skills` — List skills
- `POST /api/skills` — Create skill
- `GET /api/skills/:id` — Get skill detail
- `PUT /api/skills/:id` — Update skill
- `DELETE /api/skills/:id` — Delete skill
- `POST /api/skills/from-incident/:id` — Create skill from incident

#### Linking
- `POST /api/incidents/:id/skills` — Link skill to incident
- `DELETE /api/incidents/:id/skills/:skillId` — Unlink skill
- `GET /api/skills/:id/incidents` — Get incidents linked to skill

### 6.3 Database Schema (PostgreSQL)

```sql
-- Incidents table
CREATE TABLE incidents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    timestamp TIMESTAMP NOT NULL,
    resolved_at TIMESTAMP,
    service VARCHAR(100) NOT NULL,
    location_type VARCHAR(20) CHECK (location_type IN ('kubernetes', 'database', 'other')),
    cluster VARCHAR(100),
    namespace VARCHAR(100),
    project VARCHAR(100),
    tags TEXT[] DEFAULT '{}',
    priority VARCHAR(20) NOT NULL DEFAULT 'normal' CHECK (priority IN ('urgent', 'normal')),
    status VARCHAR(20) NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'investigating', 'resolved')),
    severity VARCHAR(20) CHECK (severity IN ('critical', 'high', 'medium', 'low')),
    root_cause TEXT,
    resolution TEXT,
    created_by UUID REFERENCES users(id),
    search_vector TSVECTOR
);

-- Skills table
CREATE TABLE skills (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    title VARCHAR(255) NOT NULL,
    content TEXT NOT NULL,
    created_by UUID REFERENCES users(id)
);

-- Incident-Skill links
CREATE TABLE incident_skills (
    incident_id UUID REFERENCES incidents(id) ON DELETE CASCADE,
    skill_id UUID REFERENCES skills(id) ON DELETE CASCADE,
    PRIMARY KEY (incident_id, skill_id)
);

-- Users table
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Full-text search index
CREATE INDEX idx_incidents_search ON incidents USING GIN(search_vector);
CREATE INDEX idx_incidents_timestamp ON incidents(timestamp DESC);
CREATE INDEX idx_incidents_service ON incidents(service);
CREATE INDEX idx_incidents_tags ON incidents USING GIN(tags);
CREATE INDEX idx_incidents_location ON incidents(location_type);
CREATE INDEX idx_incidents_priority ON incidents(priority);
CREATE INDEX idx_incidents_status ON incidents(status);
```

### 6.4 Vector Database (Qdrant/Weaviate)

**Collections:**
1. `incidents`
   - `id` — UUID
   - `description` — text (for embedding)
   - `title` — text
   - `service` — keyword
   - `tags` — array of keywords

2. `skills`
   - `id` — UUID
   - `content` — text (for embedding)
   - `title` — text
   - `tags` — array of keywords

**Vectorizer:** OpenAI embeddings (text-embedding-3-small) or local model (Nomic or similar)

### 6.5 Deployment

```yaml
# docker-compose.yml (Phase 1)
services:
  frontend:
    build: ./frontend
    ports:
      - "3000:3000"
    environment:
      - NEXT_PUBLIC_API_URL=http://localhost:8080

  backend:
    build: ./backend
    ports:
      - "8080:8080"
    environment:
      - DATABASE_URL=postgres://postgres:password@db:5432/incidents
      - QDRANT_URL=http://qdrant:6333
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

  qdrant:
    image: qdrant/qdrant
    ports:
      - "6333:6333"
    volumes:
      - qdrant_data:/qdrant/storage
```

---

## 7. Phase 2 Features (Future)

### 7.1 Dashboard

- Incident frequency chart (line graph)
- Top affected services (bar chart)
- Recurring incidents detection
- Team workload metrics

### 7.2 iFrame Embedding

- Panel management (add, remove, configure)
- URL-based embedding
- Configurable panel sizes and positions

### 7.3 Advanced Features

- Slack/Teams notifications
- Kubernetes API integration
- External incident source import (PagerDuty, etc.)

---

## 8. Open Questions

- [x] Default admin user creation — **first person to register becomes admin**
- [x] Skill markdown storage — **database TEXT field**
- [x] Embedding model selection — **Hybrid: OpenAI for production, local (Ollama) for dev/test**
- [x] Backup strategy — **Volume snapshots (Docker volumes)**
- [x] Initial user registration — **Google OAuth, first person to register becomes admin**

---

## 9. Acceptance Criteria

### Phase 1

- [ ] User can login with username/password
- [ ] User can create incident with required fields in under 5 minutes
- [ ] User can set incident priority (urgent/normal) and status (open/investigating/resolved)
- [ ] User can list and paginate incidents
- [ ] User can filter incidents by status, priority, service, tags, date range
- [ ] User can delete incident with confirmation
- [ ] User can perform **unified search** (full-text + semantic + graph, merged results)
- [ ] Search results show title, description preview, timestamp, tags, similarity score
- [ ] User can create skills from incident resolutions
- [ ] User can search skills (full-text + semantic)
- [ ] User can link skills to incidents
- [ ] User can browse and view skill library
- [ ] System suggests creating skills for resolved incidents with detailed resolutions
- [ ] Application deploys via Docker Compose

---

## 10. UI/Navigation Structure

### 10.1 Main Navigation (Sidebar)

| Section | Sub-pages | Description |
|---------|-----------|-------------|
| **Incidents** | List, Add, Search | Core incident management |
| **Skills** | Library, Add | Skill documentation |
| **Dashboard** | (Phase 2) | Analytics placeholder |

### 10.2 Layout

- Sidebar navigation on the left
- Main content area on the right
- Search bar accessible from all pages (global)


### 10.3 Empty States

**FR-UI-001:** When no incidents exist, show:
- Empty state with headline: "No incidents yet"
- Subtext: "Add your first incident to start tracking and learning"
- Primary CTA button: "Add First Incident"
- Inline quick-start form (simplified, 3-4 fields)


**FR-UI-002:** When no skills exist, show:
- Empty state with headline: "No skills yet"
- Subtext: "Create skills from resolved incidents to build your knowledge base"
- Primary CTA button: "Add First Skill" (or link to incidents)


---

## Appendix A: Wireframe Descriptions

*(To be added after design phase — UI/UX team will provide mockups)*

### Dashboard Layout
### Incident Form
### Search Results
### Skill Editor
### Skill Library

---

**Document Version History**

| Version | Date | Changes |
|---------|------|---------|
| 1.0 | 2026-05-02 | Initial draft |
| 1.1 | 2026-05-02 | Added priority/status fields, unified search, skills searchable, flexible skills template, navigation structure, empty states |
