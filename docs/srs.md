# Software Requirement Specification (SRS)
# Incident Dashboard

---

**Document Information**

| Field | Value |
|-------|-------|
| Document ID | SRS-INCD-001 |
| Version | 1.0 |
| Date | 2026-05-02 |
| Author | Rut (DevOps Engineer / Product Owner) |
| Status | Approved |
| Project | Incident Dashboard |
| Type | Internal DevOps Tool |

---

## Table of Contents

1. [Introduction](#1-introduction)
2. [Overall Description](#2-overall-description)
3. [Specific Requirements](#3-specific-requirements)
4. [Appendices](#4-appendices)

---

## 1. Introduction

### 1.1 Purpose

This Software Requirement Specification (SRS) defines the complete requirements for the **Incident Dashboard** — an internal DevOps tool designed to help small teams (2-5 engineers) track, search, and learn from incidents across Kubernetes, databases, Kafka, and other services.

The primary objectives of this system are:

1. **Fast Search First** — Enable users to quickly find past incidents similar to current problems
2. **Knowledge Capture** — Preserve tribal knowledge (how we solved X, who knows Y)
3. **Analytics** — Provide insights on incident frequency, top affected services, recurring patterns, and team workload

This document serves as the authoritative source for all functional and non-functional requirements and will be used as the basis for design, development, and acceptance testing.

### 1.2 Scope

**In Scope (Phase 1):**

- Incident CRUD operations (Create, Read, Update, Delete)
- Unified search combining full-text, semantic (AI), and graph-based search
- Skill management (create, link, browse, search skills)
- AI-powered skill suggestions for resolved incidents
- Simple session-based authentication
- Docker Compose deployment

**Out of Scope (Phase 1):**

- External integrations (Kubernetes API, Slack, PagerDuty, Grafana)
- Complex authentication/authorization (role-based access control)
- iFrame panel embedding (Phase 2)
- Advanced dashboard charts and analytics (Phase 2)
- Cloud sync/share features
- Multi-tenant support
- Mobile applications
- API versioning

### 1.3 Definitions, Acronyms, Abbreviations

| Term | Definition |
|------|------------|
| **API** | Application Programming Interface |
| **CRUD** | Create, Read, Update, Delete |
| **GIN** | Generalized Inverted Index (PostgreSQL) |
| **iFrame** | Inline Frame (HTML element for embedding external content) |
| **Incident** | A recorded event describing a problem, outage, or failure |
| **SRS** | Software Requirement Specification |
| **TSVECTOR** | PostgreSQL full-text search data type |
| **UUID** | Universally Unique Identifier |
| **XSS** | Cross-Site Scripting |
| **AI Embedding** | Vector representation of text for semantic similarity comparison |
| **Semantic Search** | Search using meaning and context rather than exact keyword matching |
| **Graph Search** | Query traversing relationships between entities |
| **DevOps** | Development Operations — practices combining software development and IT operations |
| **Kubernetes** | Container orchestration platform (also referred to as "k8s") |

### 1.4 References

| Reference | Description | Location |
|-----------|-------------|----------|
| REQ-001 | Requirements Document | `/docs/requirements.md` |
| ARCH-001 | Technical Architecture | Section 6 of Requirements Document |
| DB-001 | Database Schema | Section 6.3 of Requirements Document |
| API-001 | API Endpoint Specification | Section 6.2 of Requirements Document |
| USER-001 | User Stories | Section 2 of Requirements Document |

### 1.5 Overview

This SRS document follows the IEEE 830-1998 standard for software requirements specifications. The subsequent sections provide:

- **Section 2 (Overall Description):** Product perspective, functions, user characteristics, operating environment, constraints, and dependencies
- **Section 3 (Specific Requirements):** Detailed functional requirements, external interfaces, performance, security, reliability, and quality attributes
- **Section 4 (Appendices):** Glossary, analysis models, and issue tracking

---

## 2. Overall Description

### 2.1 Product Perspective

The Incident Dashboard is a standalone web application consisting of three main components:

1. **Next.js Frontend** — React-based user interface for incident management, search, and skill library
2. **Go API Backend** — REST API handling business logic, search orchestration, and data operations
3. **Data Layer** — PostgreSQL for structured data (incidents, users, links) and a vector database (Qdrant/Weaviate) for semantic search

```
┌─────────────────────────────────────────────────────────────┐
│                      Next.js Frontend                        │
│  - Incident CRUD UI                                         │
│  - Search interface                                         │
│  - Skill management                                         │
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

### 2.2 Product Functions

#### 2.2.1 Incident Management

| Function | Description |
|----------|-------------|
| **Create Incident** | Add new incident with timestamp, service, tags, title, description. System generates UUID and timestamps automatically. |
| **List Incidents** | Display incidents in paginated table view with sorting and filtering by status, priority, service, tags, date range. |
| **View Incident** | Display full incident details including linked skills and related incidents (semantic similarity). |
| **Update Incident** | Modify incident fields including status transitions (open → investigating → resolved). |
| **Delete Incident** | Remove incident with user confirmation. Cascading deletion of skill links. |

#### 2.2.2 Search Capabilities

| Function | Description |
|----------|-------------|
| **Full-Text Search** | Keyword search across title, description, root_cause, resolution using PostgreSQL TSVECTOR |
| **Semantic Search** | Natural language query to find similar incidents using vector embeddings |
| **Graph Search** | Query by connected entities (same service, tags, cluster, recursive connections) |
| **Unified Search** | Single search bar that combines all three search types and merges ranked results |

#### 2.2.3 Skill Management

| Function | Description |
|----------|-------------|
| **Create Skill** | Add skill using Markdown editor with flexible template |
| **Create from Incident** | Generate skill from incident's resolution content |
| **Link to Incident** | Associate existing skills with incidents |
| **Browse Library** | View all skills in searchable library |
| **AI Suggestions** | Prompt user to create skill when resolved incident has detailed resolution |

### 2.3 User Classes and Characteristics

| User Class | Description | Privileges |
|------------|-------------|------------|
| **DevOps Engineer** | Primary user — creates incidents, searches knowledge base, documents solutions | Full CRUD on own incidents, full CRUD on skills, search, suggestions |
| **System Administrator** | Initial setup, user management (Phase 2) | User creation, system configuration |

**User Characteristics:**

- **Technical Proficiency:** High — users are experienced DevOps engineers
- **Primary Use Case:** Quick problem resolution — find existing solutions fast
- **Time Constraints:** Need to log incidents in under 5 minutes
- **Knowledge Level:** Deep understanding of systems (Kubernetes, databases, Kafka)

### 2.4 Operating Environment

| Component | Specification |
|-----------|---------------|
| **Frontend** | Modern web browsers (Chrome, Firefox, Safari, Edge — latest 2 versions) |
| **Backend** | Linux-based server (Ubuntu 20.04+ or containerized) |
| **Database** | PostgreSQL 16+ |
| **Vector DB** | Qdrant or Weaviate |
| **Container Runtime** | Docker with Docker Compose |
| **Network** | Internal network access to services |

### 2.5 Design and Implementation Constraints

| Constraint | Description |
|------------|-------------|
| **Language** | Frontend: TypeScript with Next.js; Backend: Go |
| **Architecture** | RESTful API, separation of concerns (handlers, services, models) |
| **Database** | PostgreSQL for structured data, vector DB for embeddings |
| **Deployment** | Single docker-compose.yml for all services |
| **Authentication** | Simple session-based (cookie), no OAuth/SAML |
| **No External Integrations** | Phase 1 does not connect to Kubernetes API, monitoring tools, or notification systems |

### 2.6 Assumptions and Dependencies

| Item | Assumption/Dependency |
|------|---------------------|
| **Embedding Model** | **HYBRID: OpenAI for production, local (Ollama) for development/testing** |
| **Authentication** | **Google OAuth** — users sign in with Google accounts |
| **Admin User** | **First person to register becomes admin**, can promote others |
| **Vector DB** | Qdrant (chosen for Go SDK maturity) |
| **Backup Strategy** | **Volume snapshots via Docker volumes** |
| **External Dependencies** | Internet access required for OpenAI API (production), Google OAuth |
| **Data Volume** | Must support 10,000+ incidents without degradation |
| **Response Time** | Search results within 2 seconds, page load under 1 second (cached) |

---

## 3. Specific Requirements

### 3.1 External Interface Requirements

#### 3.1.1 User Interfaces

##### 3.1.1.1 Navigation Structure

**Screen Hierarchy:**

```
├── Login Page
│   └── Dashboard (after login)
│       ├── Incidents
│       │   ├── List View (default)
│       │   ├── Add Incident Form
│       │   ├── Incident Detail View
│       │   └── Search Results
│       ├── Skills
│       │   ├── Library (list view)
│       │   ├── Add/Edit Skill Form
│       │   └── Skill Detail View
│       └── Dashboard (Phase 2 — placeholder)
```

**Layout Specification:**

- Sidebar navigation on the left (collapsible on mobile)
- Main content area on the right
- Global search bar accessible from all pages
- Responsive design for desktop (primary) and tablet (secondary)

##### 3.1.1.2 UI Screen Specifications

| Screen | Description | Key Components |
|--------|-------------|----------------|
| **Login** | Username/password form | Username field, Password field, Login button, Error message area |
| **Incident List** | Paginated table of incidents | Filter bar, Sort options, Pagination controls, Action buttons (View, Edit, Delete) |
| **Add/Edit Incident** | Form with all incident fields | All required and optional fields per data model, Save/Cancel buttons |
| **Incident Detail** | Full incident view | All fields, Linked skills section, Related incidents section |
| **Skill Library** | Grid/list of skills | Search bar, Filter by tag, Skill cards with preview |
| **Skill Editor** | Markdown editor | Title field, Markdown editor, Template suggestions, Save/Cancel |
| **Search Results** | Unified results display | Tabs for search types, Result cards with similarity scores |

##### 3.1.1.3 Empty States

**Empty Incidents State (FR-UI-001):**
- Headline: "No incidents yet"
- Subtext: "Add your first incident to start tracking and learning"
- Primary CTA button: "Add First Incident"
- Inline quick-start form (simplified, 3-4 fields: Title, Service, Description)

**Empty Skills State (FR-UI-002):**
- Headline: "No skills yet"
- Subtext: "Create skills from resolved incidents to build your knowledge base"
- Primary CTA button: "Add First Skill" (or link to incidents)

#### 3.1.2 Hardware Interfaces

| Interface | Specification |
|-----------|---------------|
| **Server Hardware** | Minimum 4 CPU cores, 8GB RAM for production |
| **Storage** | Minimum 50GB for PostgreSQL data, 10GB for vector DB |
| **Network** | 1Gbps internal network |

#### 3.1.3 Software Interfaces

| Interface | Specification |
|-----------|---------------|
| **PostgreSQL** | Version 16+, accessible via `DATABASE_URL` environment variable |
| **Qdrant/Weaviate** | Accessible via `QDRANT_URL` or `WEAVIATE_URL` environment variable |
| **OpenAI API** | For embeddings (if using cloud service) |

#### 3.1.4 Communication Interfaces

| Interface | Type | Description |
|-----------|------|-------------|
| **Frontend → Backend** | HTTP/REST | JSON payloads over HTTPS (or HTTP for local dev) |
| **Backend → PostgreSQL** | lib/pq or pgx driver | Parameterized queries |
| **Backend → Vector DB** | REST API client | gRPC or HTTP for vector operations |
| **Cookie-based Sessions** | Browser cookie | `session_id` cookie for authentication |

#### 3.1.5 API Endpoints

##### Authentication Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/auth/login` | Login with username/password, returns session cookie |
| POST | `/api/auth/logout` | Invalidate session, clear cookie |
| GET | `/api/auth/me` | Return current authenticated user info |

##### Incident Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/incidents` | List incidents (paginated, filterable) |
| POST | `/api/incidents` | Create new incident |
| GET | `/api/incidents/:id` | Get incident by ID |
| PUT | `/api/incidents/:id` | Update incident |
| DELETE | `/api/incidents/:id` | Delete incident (with confirmation) |
| POST | `/api/incidents/:id/skills` | Link skill to incident |
| DELETE | `/api/incidents/:id/skills/:skillId` | Unlink skill from incident |

##### Search Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/search` | Unified search (full-text + semantic + graph) |
| GET | `/api/search/fulltext?q=` | Full-text search only |
| GET | `/api/search/semantic?q=` | Semantic search only |
| GET | `/api/search/skills` | Search skills (full-text + semantic) |
| GET | `/api/search/related/:id` | Find related incidents for specific incident |

##### Skill Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/skills` | List all skills |
| POST | `/api/skills` | Create new skill |
| GET | `/api/skills/:id` | Get skill by ID |
| PUT | `/api/skills/:id` | Update skill |
| DELETE | `/api/skills/:id` | Delete skill |
| POST | `/api/skills/from-incident/:id` | Create skill from incident's resolution |
| GET | `/api/skills/:id/incidents` | Get incidents linked to skill |

---

### 3.2 Functional Requirements

This section details all functional requirements organized by feature area.

#### 3.2.1 Incident Management

##### FR-INC-001: Create Incident

**Description:** User can create a new incident with required fields.

**Required Fields:**
| Field | Type | Validation | Default |
|-------|------|------------|---------|
| timestamp | TIMESTAMP | Required, valid datetime | Current time |
| service | VARCHAR(100) | Required, max 100 chars | — |
| tags | TEXT[] | Required, comma-separated input | Empty array |
| title | VARCHAR(255) | Required, max 255 chars | — |
| description | TEXT | Required, min 1 char | — |

**Optional Fields:**
| Field | Type | Validation |
|-------|------|------------|
| resolved_at | TIMESTAMP | Valid datetime, >= timestamp |
| cluster | VARCHAR(100) | Max 100 chars |
| namespace | VARCHAR(100) | Max 100 chars |
| severity | ENUM | critical, high, medium, low |
| root_cause | TEXT | Any text |
| resolution | TEXT | Any text |

**Auto-Generated Fields:**
| Field | Source |
|-------|--------|
| id | UUID v4 |
| created_at | Current timestamp |
| updated_at | Current timestamp |
| status | "open" (default) |
| priority | "normal" (default) |

**Acceptance Criteria:**
- [ ] Form displays all required and optional fields
- [ ] User can input tags as comma-separated values
- [ ] System converts comma-separated tags to TEXT[] array
- [ ] Timestamp defaults to current time but is editable
- [ ] System auto-generates UUID, created_at, updated_at
- [ ] Form submission completes within 5 seconds
- [ ] On success, user is redirected to incident detail page
- [ ] On validation error, inline error messages display next to fields
- [ ] System validates all fields before submission

---

##### FR-INC-002: List Incidents

**Description:** Display incidents in a paginated table view.

**Display Columns:**
| Column | Source Field | Sortable |
|--------|--------------|----------|
| Title | incident.title | Yes |
| Timestamp | incident.timestamp | Yes (default) |
| Status | incident.status | Yes |
| Priority | incident.priority | Yes |
| Service | incident.service | Yes |
| Tags | incident.tags | No |
| Severity | incident.severity | Yes |

**Pagination:**
| Parameter | Value |
|-----------|-------|
| Default page size | 20 incidents per page |
| Maximum page size | 100 incidents per page |
| Sort order | Timestamp descending (newest first) |

**Filters:**
| Filter | Type | Source Field |
|--------|------|--------------|
| Status | Multi-select | incident.status |
| Priority | Multi-select | incident.priority |
| Service | Multi-select | incident.service |
| Tags | Multi-select | incident.tags |
| Date Range | Start/End date | incident.timestamp |

**Acceptance Criteria:**
- [ ] Table displays all specified columns
- [ ] Default sort is timestamp descending
- [ ] User can change sort column and direction
- [ ] Pagination controls show current page and total pages
- [ ] User can navigate to next/previous page
- [ ] User can jump to specific page number
- [ ] Filter panel shows all filter options
- [ ] Selected filters persist during session
- [ ] "Clear filters" button resets all filters
- [ ] Table updates immediately when filters change
- [ ] Loading spinner displays during data fetch

---

##### FR-INC-003: Update Incident Status

**Description:** User can update incident status through lifecycle.

**Status Flow:**
```
open → investigating → resolved
```

**Acceptance Criteria:**
- [ ] Status dropdown shows available transitions from current status
- [ ] When status changes to "resolved", modal prompts for resolution field
- [ ] resolution field is required before confirming status change
- [ ] resolved_at auto-sets to current timestamp when status becomes "resolved"
- [ ] Status change is reflected immediately in UI
- [ ] API returns updated incident with new status and resolved_at

---

##### FR-INC-004: Delete Incident

**Description:** User can delete an incident with confirmation.

**Acceptance Criteria:**
- [ ] "Delete" button visible on incident list and detail views
- [ ] Clicking delete shows confirmation modal
- [ ] Modal displays: "Are you sure you want to delete '[incident title]'?"
- [ ] Modal has "Cancel" and "Delete" buttons
- [ ] "Delete" button is styled as destructive action (red)
- [ ] Confirming deletion removes incident from database
- [ ] Deletion cascades to remove incident_skill links
- [ ] After deletion, user is redirected to incident list
- [ ] Toast notification confirms successful deletion

---

##### FR-INC-005: View Incident Detail

**Description:** Display full incident details on dedicated page.

**Displayed Information:**
| Section | Fields |
|---------|--------|
| Header | Title, Status badge, Priority badge |
| Timeline | timestamp, resolved_at |
| Classification | Service, Severity, Location fields |
| Description | Full description text |
| Root Cause | Root cause text (if set) |
| Resolution | Resolution text (if set) |
| Metadata | Tags, created_by, created_at, updated_at |

**Related Content:**
| Section | Content |
|---------|---------|
| Linked Skills | List of skills linked to this incident |
| Related Incidents | Top 5 incidents with highest semantic similarity |

**Acceptance Criteria:**
- [ ] All incident fields display correctly
- [ ] Linked skills section shows skill cards with title and preview
- [ ] Clicking a linked skill navigates to skill detail
- [ ] Related incidents section shows similarity scores
- [ ] "Add Skill" button links existing skills to incident
- [ ] "Create Skill" button creates new skill from resolution
- [ ] Edit button navigates to edit form
- [ ] Back button returns to incident list

---

#### 3.2.2 Search Functionality

##### FR-SCH-001: Unified Search

**Description:** Single search bar executes full-text, semantic, and graph search simultaneously, merging results by combined relevance.

**Acceptance Criteria:**
- [ ] Global search bar appears in header/navigation
- [ ] Search input accepts natural language queries
- [ ] Search triggers on Enter key or search button click
- [ ] Results page shows combined results from all search types
- [ ] Each result includes source type indicator (full-text, semantic, graph)
- [ ] Results sorted by combined relevance score
- [ ] Similarity score displayed for semantic matches
- [ ] Result count displayed per search type
- [ ] Response time under 2 seconds for 10,000+ incidents

---

##### FR-SCH-002: Full-Text Search

**Description:** Keyword search using PostgreSQL TSVECTOR.

**Searched Fields:**
- incident.title
- incident.description
- incident.root_cause
- incident.resolution

**Acceptance Criteria:**
- [ ] Supports exact keyword matching
- [ ] Supports partial matching (substring)
- [ ] Supports stemming (e.g., "running" matches "run")
- [ ] Results ranked by relevance score
- [ ] GIN index ensures fast queries
- [ ] Search is case-insensitive

---

##### FR-SCH-003: Semantic Search

**Description:** Natural language search using vector embeddings.

**Configuration:**
| Parameter | Value |
|-----------|-------|
| Vector DB | Qdrant or Weaviate |
| Embedding Model | OpenAI text-embedding-3-small or local equivalent |
| Top Results | Top 10 similar incidents |

**Acceptance Criteria:**
- [ ] User enters natural language description
- [ ] System converts query to vector embedding
- [ ] Vector DB returns incidents with similarity >= threshold
- [ ] Results include similarity score (0-1 scale)
- [ ] Results sorted by similarity score (highest first)
- [ ] Embeddings stored for title and description fields

---

##### FR-SCH-004: Graph Search

**Description:** Query incidents by connected entities.

**Query Types:**
| Type | Description |
|------|-------------|
| Same Service | All incidents with identical service |
| Same Tags | All incidents sharing any tag |
| Same Cluster | All incidents with identical cluster |
| Recursive | incident → skill → other incidents |

**Implementation:**
- PostgreSQL recursive CTEs or ltree extension

**Acceptance Criteria:**
- [ ] User can select graph-based query type
- [ ] Results include direct and indirect connections
- [ ] Connection path displayed in results
- [ ] Maximum recursion depth: 3 levels

---

##### FR-SCH-005: Search Results Display

**Result Card Contents:**
| Field | Source | Truncation |
|-------|--------|------------|
| Title | incident.title | Max 100 chars |
| Description | incident.description | First 100 chars |
| Timestamp | incident.timestamp | Full datetime |
| Tags | incident.tags | Comma-separated |
| Service | incident.service | Full value |
| Similarity Score | Calculated | 2 decimal places |

**Acceptance Criteria:**
- [ ] Results display as cards in scrollable list
- [ ] Each card shows all specified fields
- [ ] Truncated text shows ellipsis (...)
- [ ] Clicking card navigates to incident detail
- [ ] Filter options: service, tag, date range
- [ ] "Load more" button for pagination (not page numbers)

---

#### 3.2.3 Skills Management

##### FR-SKL-001: Create Skill

**Description:** User creates skill using Markdown editor.

**Required Fields:**
| Field | Type | Validation |
|-------|------|------------|
| title | VARCHAR(255) | Required, unique, max 255 chars |
| content | TEXT | Required, Markdown content |

**Template Structure (Suggested):**
```markdown
# [Title]

[Free-form content: Problem, Symptoms, Root Cause, Resolution, Notes]

Tags: [tag1, tag2]
Related Services: [service1, service2]
```

**Acceptance Criteria:**
- [ ] Markdown editor supports preview mode
- [ ] Template suggestions appear but are not enforced
- [ ] Title field validates for uniqueness
- [ ] Content supports full Markdown syntax
- [ ] Save creates skill with created_at, updated_at
- [ ] Cancel discards changes and returns to library

---

##### FR-SKL-002: Create Skill from Incident

**Description:** Generate skill from incident's resolution.

**Trigger:** User clicks "Create Skill" button on incident detail

**Acceptance Criteria:**
- [ ] Pre-populates title: "Resolution for: [incident.title]"
- [ ] Pre-populates content from incident resolution field
- [ ] Pre-populates tags from incident tags
- [ ] User can edit before saving
- [ ] Saving creates new skill and links to incident

---

##### FR-SKL-003: Link Skill to Incident

**Description:** Associate existing skill with incident.

**Acceptance Criteria:**
- [ ] "Link Skill" button on incident detail
- [ ] Opens modal with skill search/select
- [ ] Selected skill added to incident_skills table
- [ ] Linked skill appears in incident's Linked Skills section
- [ ] Duplicate links are prevented (same skill+incident)
- [ ] User can unlink skill (delete link)

---

##### FR-SKL-004: AI Skill Suggestions

**Description:** System suggests creating skill for resolved incidents.

**Suggestion Criteria (ALL must be true):**
- Incident has resolved_at timestamp (status = "resolved")
- Incident's resolution field is non-empty
- Resolution content has minimum 50 characters
- No existing skill semantically matches incident (similarity < 0.85)

**Important Note:** Severity is NOT used for AI suggestions — it is for display/filtering only.

**Acceptance Criteria:**
- [ ] Suggestion appears as notification/banner on incident detail
- [ ] Message: "This incident has a detailed resolution. Consider creating a skill?"
- [ ] "Create Skill" button triggers skill creation flow
- [ ] "Dismiss" button hides suggestion for this incident
- [ ] Suggestions are NOT automatic — user decides
- [ ] System checks similarity threshold before showing suggestion

---

##### FR-SKL-005: Search Skills

**Description:** Search skill library using full-text and semantic search.

**Acceptance Criteria:**
- [ ] Search bar in skill library
- [ ] Full-text search across title and content
- [ ] Semantic search using natural language
- [ ] Results show title, content preview (100 chars), tags
- [ ] Clicking result navigates to skill detail

---

##### FR-SKL-006: Browse Skill Library

**Description:** View all skills in searchable library.

**Display:**
| Field | Description |
|-------|-------------|
| Title | Skill title |
| Preview | First 100 chars of content |
| Tags | Skill tags (if any) |
| Created | creation timestamp |

**Acceptance Criteria:**
- [ ] Grid or list view of skill cards
- [ ] Filter by tag
- [ ] Sort by title, created date
- [ ] Pagination (20 per page default)
- [ ] Empty state when no skills exist

---

#### 3.2.4 Authentication

##### FR-AUTH-001: Login

**Description:** Simple session-based authentication.

**Acceptance Criteria:**
- [ ] Login form: username and password fields
- [ ] Submit validates credentials against database
- [ ] Success sets session cookie and redirects to dashboard
- [ ] Failure shows error: "Invalid username or password"
- [ ] Session expires after 24 hours of inactivity
- [ ] Passwords hashed with bcrypt

---

##### FR-AUTH-002: Session Management

**Acceptance Criteria:**
- [ ] Logged-in user sees username in header
- [ ] "Logout" option in user menu
- [ ] Logout clears session and redirects to login
- [ ] Unauthenticated access to /api/* returns 401
- [ ] Unauthenticated access to /app/* redirects to login

---

#### 3.2.5 Error Handling

##### FR-ERR-001: Validation Errors

**Acceptance Criteria:**
- [ ] Inline error messages appear next to invalid fields
- [ ] Error messages are user-friendly (not technical)
- [ ] Form submission blocked until all required fields valid
- [ ] Error summary at top of form if multiple errors

##### FR-ERR-002: API Errors

**HTTP Status Codes:**
| Code | Scenario |
|------|----------|
| 400 | Invalid request body, missing required fields |
| 401 | Not authenticated |
| 404 | Resource not found |
| 409 | Conflict (duplicate title, link already exists) |
| 500 | Internal server error |

**Error Response Format:**
```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Human-readable error message",
    "details": [
      {"field": "title", "message": "Title is required"}
    ]
  }
}
```

##### FR-ERR-003: UI Error States

**Acceptance Criteria:**
- [ ] Network errors show toast: "Unable to connect. Please try again."
- [ ] 404 pages show friendly message with "Go Home" link
- [ ] Form save failures show error at top of form
- [ ] Search failures show: "Search unavailable. Please try again."

---

### 3.3 Performance Requirements

| Requirement | Target | Measurement |
|-------------|--------|-------------|
| Search response time | < 2 seconds | From query submission to results display |
| Page load time (cached) | < 1 second | First contentful paint |
| Page load time (uncached) | < 3 seconds | First contentful paint |
| Incident creation | < 5 seconds | Form submission to confirmation |
| Support concurrent users | 10+ | Simultaneous active sessions |
| Data volume | 10,000+ incidents | Without performance degradation |

### 3.4 Security Requirements

| Requirement | Implementation |
|-------------|----------------|
| Password Storage | bcrypt with cost factor >= 12 |
| SQL Injection Prevention | Parameterized queries for all DB operations |
| XSS Prevention | Sanitize all user input, output encoding |
| Session Management | HttpOnly cookies, secure flag in production |
| Authentication | Required for all API endpoints (except login) |
| Input Validation | Server-side validation of all inputs |

### 3.5 Reliability Requirements

| Requirement | Target |
|-------------|--------|
| Availability | 99% uptime (during business hours) |
| Data Integrity | No data loss on normal operations |
| Recovery | Restore from backup within 1 hour |
| Error Rate | < 1% of requests result in server errors |

### 3.6 Software Quality Attributes

| Attribute | Requirement |
|-----------|-------------|
| **Maintainability** | Code follows Go best practices, clear package structure |
| **Extensibility** | Modular architecture, easy to add new features |
| **Usability** | Intuitive UI, minimal learning curve for DevOps engineers |
| **Scalability** | Horizontal scaling ready (stateless backend) |
| **Testability** | Unit tests for core business logic |

### 3.7 Business Rules

| Rule ID | Description |
|---------|-------------|
| BR-001 | Incident status transitions: open → investigating → resolved (forward only) |
| BR-002 | resolved_at auto-sets when status becomes "resolved" |
| BR-003 | Resolution field required when changing status to "resolved" |
| BR-004 | Skill suggestions only for resolved incidents with 50+ char resolutions |
| BR-005 | No duplicate links between same incident and skill |
| BR-006 | Skill titles must be unique across the system |
| BR-007 | Session timeout: 24 hours of inactivity |

### 3.8 Data Validation Rules

| Field | Validation Rules |
|-------|-----------------|
| incident.title | Required, 1-255 characters, trim whitespace |
| incident.description | Required, 1+ characters |
| incident.service | Required, 1-100 characters |
| incident.tags | Required, convert comma-separated to array, empty array if none |
| incident.timestamp | Required, valid datetime |
| incident.resolved_at | Optional, if provided must be >= timestamp |
| skill.title | Required, unique, 1-255 characters |
| skill.content | Required, 1+ characters |
| user.username | Required, unique, 3-100 characters, alphanumeric + underscore |
| user.password | Required, minimum 8 characters |

---

## 4. Appendices

### Appendix A: Glossary

| Term | Definition |
|------|------------|
| **Acceptance Criteria** | Conditions that must be met for a feature to be accepted |
| **API** | Application Programming Interface |
| **bcrypt** | Password hashing algorithm |
| **GIN Index** | Generalized Inverted Index for fast text search |
| **HTTP** | Hypertext Transfer Protocol |
| **JSON** | JavaScript Object Notation |
| **Middleware** | Software component connecting other components |
| **REST** | Representational State Transfer — API architecture style |
| **Semantic Search** | Search based on meaning rather than exact keywords |
| **TSVECTOR** | PostgreSQL data type for full-text search |
| **UUID** | Universally Unique Identifier |
| **Vector Embedding** | Numerical representation of text for similarity comparison |

### Appendix B: Analysis Models

#### B.1 Entity-Relationship Diagram (Conceptual)

```
┌──────────────┐     ┌─────────────────┐     ┌──────────────┐
│    USER      │     │    INCIDENT     │     │    SKILL     │
├──────────────┤     ├─────────────────┤     ├──────────────┤
│ id (PK)      │     │ id (PK)         │     │ id (PK)      │
│ username     │     │ created_at      │     │ created_at   │
│ password_hash│     │ updated_at      │     │ updated_at   │
│ created_at   │     │ title           │     │ title        │
└──────────────┘     │ description     │     │ content      │
      │              │ timestamp       │     │ created_by   │
      │              │ resolved_at     │     └──────────────┘
      │              │ service         │            │
      │              │ location_type    │            │
      │              │ cluster         │            │
      │              │ namespace       │            │
      │              │ project         │            │
      │              │ tags            │            │
      │              │ priority        │            │
      │              │ status          │            │
      │              │ severity        │            │
      │              │ root_cause      │            │
      │              │ resolution      │            │
      │              │ created_by (FK) │            │
      │              │ search_vector   │            │
      │              └─────────────────┘            │
      │                     │                       │
      │              ┌──────┴──────┐                │
      │              │             │                │
      │    ┌─────────▼─────────┐  │                │
      │    │  INCIDENT_SKILL   │  └────────────────┘
      │    │  (Link Table)     │
      │    ├───────────────────┤
      │    │ incident_id (FK) │
      │    │ skill_id (FK)    │
      │    └───────────────────┘
```

#### B.2 State Machine: Incident Status

```
      ┌──────────┐
      │   OPEN   │──────────────┐
      └─────┬────┘              │
            │                   │
      ┌─────▼─────┐             │
      │INVESTIGAT-│             │
      │   ING    │             │
      └─────┬─────┘             │
            │                   │
      ┌─────▼─────┐             │
      │ RESOLVED  │◄───────────┘
      └───────────┘
```

#### B.3 Component Architecture

```
┌──────────────────────────────────────────────────────────────┐
│                         FRONTEND (Next.js)                    │
├──────────────────────────────────────────────────────────────┤
│  Pages:                                                      │
│  ├── /login           → LoginPage component                  │
│  ├── /incidents       → IncidentListPage component           │
│  ├── /incidents/new   → AddIncidentPage component            │
│  ├── /incidents/:id   → IncidentDetailPage component         │
│  ├── /skills          → SkillLibraryPage component            │
│  ├── /skills/new      → AddSkillPage component               │
│  └── /skills/:id      → SkillDetailPage component            │
│                                                              │
│  Components:                                                 │
│  ├── Layout/Header    → Navigation header with search        │
│  ├── Layout/Sidebar   → Sidebar navigation                   │
│  ├── Incident/Form    → Incident form with validation        │
│  ├── Incident/Card    → Incident result card                 │
│  ├── Skill/Editor     → Markdown editor for skills            │
│  └── Search/Results   → Unified search results display        │
└──────────────────────────────────────────────────────────────┘
                              │ HTTP/REST
                              ▼
┌──────────────────────────────────────────────────────────────┐
│                         BACKEND (Go)                          │
├──────────────────────────────────────────────────────────────┤
│  Handlers:                                                   │
│  ├── auth.go         → Authentication endpoints              │
│  ├── incidents.go    → Incident CRUD endpoints               │
│  ├── skills.go       → Skill CRUD endpoints                  │
│  └── search.go       → Search endpoints                      │
│                                                              │
│  Services:                                                   │
│  ├── incident.go      → Incident business logic               │
│  ├── skill.go         → Skill business logic                 │
│  ├── search.go        → Search orchestration                 │
│  └── embedding.go     → Vector embedding operations           │
│                                                              │
│  Models:                                                     │
│  ├── incident.go      → Incident struct and validation        │
│  ├── skill.go         → Skill struct and validation           │
│  ├── user.go          → User struct and validation            │
│  └── response.go      → API response structures               │
└──────────────────────────────────────────────────────────────┘
         │                    │                    │
         ▼                    ▼                    ▼
┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐
│   PostgreSQL    │  │  Vector DB      │  │   File Store    │
│   - incidents   │  │  (Qdrant)       │  │   (local)       │
│   - skills      │  │  - embeddings   │  │   - .md files   │
│   - users       │  │                 │  │     (future)    │
│   - links       │  │                 │  │                 │
└─────────────────┘  └─────────────────┘  └─────────────────┘
```

### Appendix C: Issues List

| Issue ID | Description | Status | Priority |
|----------|-------------|--------|----------|
| ISS-001 | Embedding model selection (OpenAI vs local) | Open | Medium |
| ISS-002 | Default admin user creation (auto-create vs invite) | Open | Medium |
| ISS-003 | Backup strategy for PostgreSQL + vector DB | Open | Low |
| ISS-004 | Initial user registration flow (open vs invite-only) | Open | Medium |
| ISS-005 | Vector DB selection (Qdrant vs Weaviate) | Open | Medium |

---

**Document Approval**

| Role | Name | Date | Signature |
|------|------|------|-----------|
| Product Owner | Rut | 2026-05-02 | _______________ |
| Technical Lead | (Pending) | — | _______________ |
| QA Lead | (Pending) | — | _______________ |

---

**End of Document**