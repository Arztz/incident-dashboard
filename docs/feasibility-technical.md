# Technical Feasibility Study — Incident Dashboard

**Version:** 1.0  
**Date:** 2026-05-02  
**Author:** System Architect  
**Status:** Draft  
**Project:** Incident Dashboard  

---

## Table of Contents

1. [Executive Summary](#1-executive-summary)
2. [Tech Stack Viability](#2-tech-stack-viability)
3. [Architecture Concerns](#3-architecture-concerns)
4. [Technical Risks & Mitigations](#4-technical-risks--mitigations)
5. [Dependencies](#5-dependencies)
6. [Integration Challenges](#6-integration-challenges)
7. [Recommendations](#7-recommendations)
8. [Conclusion](#8-conclusion)

---

## 1. Executive Summary

This feasibility study evaluates the technical viability of building an Incident Dashboard with Next.js frontend, Go backend, PostgreSQL with full-text search, and a vector database (Qdrant or Weaviate) for semantic search.

**Overall Verdict: FEASIBLE with moderate complexity**

The proposed tech stack is well-suited for the requirements. Primary complexity lies in:
1. Search orchestration (unified search merging 3 search types)
2. PostgreSQL ↔ Vector DB synchronization
3. Embedding pipeline management

### Complexity Assessment

| Component | Complexity | Notes |
|-----------|------------|-------|
| Next.js Frontend | Low | Mature framework, well-documented patterns |
| Go Backend | Medium | Requires careful API design for unified search |
| PostgreSQL Full-Text | Low | Battle-tested, native TSVECTOR support |
| Vector DB Integration | Medium-High | Sync complexity, embedding pipeline |
| Docker Compose | Low | Standard deployment pattern |

---

## 2. Tech Stack Viability

### 2.1 Next.js (Frontend)

| Aspect | Assessment | Details |
|--------|-------------|---------|
| **Maturity** | Excellent | v14+ stable, App Router is production-ready |
| **TypeScript** | Excellent | First-class support, strict mode compatible |
| **State Management** | Flexible | Server Components + minimal client state |
| **UI Libraries** | Good | shadcn/ui, Tailwind CSS work well |
| **Deployment** | Easy | Vercel, Docker, or any Node host |
| **Risk Level** | **LOW** | Well-established, large community |

**Assessment:** Next.js is an excellent choice for this internal tool. Server Components reduce client-side JavaScript, and the App Router provides clean file-based routing.

**Recommended Configuration:**
- Next.js 14+ with App Router
- TypeScript strict mode
- Tailwind CSS for styling
- React Hook Form for form handling

---

### 2.2 Go (Backend API)

| Aspect | Assessment | Details |
|--------|-------------|---------|
| **REST API** | Excellent | Chi, Gin, or standard net/http — all mature |
| **Database Drivers** | Excellent | pgx/pgxpool for PostgreSQL |
| **Vector DB Clients** | Good | Qdrant has official Go SDK; Weaviate has community Go client |
| **JSON Handling** | Excellent | Native encoding/json, no third-party needed |
| **Performance** | Excellent | Minimal memory footprint, fast startup |
| **Risk Level** | **LOW-MEDIUM** | Vector DB client maturity varies |

**Assessment:** Go is well-suited for this API. The main consideration is choosing mature libraries for vector operations.

**Recommended Libraries:**
- **HTTP Router:** `go-chi/chi` (lightweight, idiomatic)
- **Database:** `jackc/pgx/v5` (PostgreSQL driver)
- **Vector DB:** Qdrant Go SDK (official, actively maintained)
- **Authentication:** `golang-jwt/jwt` with cookies

---

### 2.3 PostgreSQL

| Aspect | Assessment | Details |
|--------|-------------|---------|
| **Full-Text Search** | Excellent | TSVECTOR + GIN indexes, native support |
| **JSON Support** | Excellent | JSONB for flexible data if needed |
| **Recursive Queries** | Good | CTEs for graph traversal |
| **Array Types** | Excellent | TEXT[] for tags, native support |
| **Migrations** | Good | golang-migrate, goose, or sql-migrate |
| **Risk Level** | **LOW** | Battle-tested, enterprise-grade |

**Assessment:** PostgreSQL fully supports all data model requirements. Full-text search is mature and performant.

**Key Features Used:**
```sql
-- Full-text search with TSVECTOR
search_vector TSVECTOR -- generated column

-- GIN index for fast text search
CREATE INDEX idx_incidents_search ON incidents USING GIN(search_vector);

-- Tags array with GIN index
tags TEXT[] DEFAULT '{}'
CREATE INDEX idx_incidents_tags ON incidents USING GIN(tags);
```

---

### 2.4 Vector Database (Qdrant vs Weaviate)

| Feature | Qdrant | Weaviate |
|---------|--------|----------|
| **Go Client Maturity** | Official SDK, actively maintained | Community client, less active |
| **Deployment** | Single binary or Docker | Docker, Kubernetes |
| **Memory Usage** | Lower (~100MB base) | Higher (~500MB base) |
| **API Complexity** | Simpler | More features, steeper learning |
| **Filtering** | Good | Excellent (GraphQL-like) |
| **BM25 Support** | Yes | Yes |
| **HNSW Algorithm** | Yes | Yes |
| **Recommended For** | This project | Complex graph features |
| **Risk Level** | **MEDIUM** | **MEDIUM** |

**Assessment:** **Qdrant is recommended** for this project due to:
- Official Go SDK with better maintenance
- Lower resource footprint (important for small team)
- Simpler API surface
- Sufficient for semantic search requirements

**Alternative:** If Weaviate is preferred for its filtering capabilities, accept the steeper learning curve.

---

### 2.5 Docker Compose Deployment

| Aspect | Assessment | Details |
|--------|-------------|---------|
| **Local Development** | Excellent | Standard pattern, well-understood |
| **Production** | Acceptable | Works for single-node deployments |
| **Scaling** | Limited | Not ideal for multi-node without K8s |
| **Monitoring** | Needs add-ons | Requires additional tooling |
| **Risk Level** | **LOW** | Stable, well-documented |

**Assessment:** Docker Compose is appropriate for the stated team size (2-5 engineers) and scope.

---

## 3. Architecture Concerns

### 3.1 API Design Complexity

**Concern:** The API needs to handle three distinct search types that must be orchestrated into a unified result.

**Analysis:**

```
Unified Search Request
         │
         ▼
┌────────────────────────────────────────────────────┐
│              Search Orchestration Layer             │
│                                                    │
│  ┌──────────────┐  ┌──────────────┐  ┌───────────┐ │
│  │  Full-Text   │  │   Semantic   │  │   Graph   │ │
│  │   (Postgres) │  │  (Qdrant)    │  │ (Postgres)│ │
│  └──────────────┘  └──────────────┘  └───────────┘ │
│         │                │                  │      │
│         ▼                ▼                  ▼      │
│  ┌─────────────────────────────────────────────┐  │
│  │            Result Merger & Ranker            │  │
│  │  - Score normalization (0-1)                 │  │
│  │  - Weighted combination                      │  │
│  │  - Deduplication                             │  │
│  └─────────────────────────────────────────────┘  │
└────────────────────────────────────────────────────┘
                    │
                    ▼
            Unified Results
```

**Complexity:** MEDIUM

**Key Decisions Needed:**
1. Score normalization strategy
2. Weight allocation (e.g., 40% semantic, 40% full-text, 20% graph)
3. Result pagination approach (paginate merged results or fetch per-source)

---

### 3.2 Data Flow Between Components

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│  Next.js    │────▶│   Go API    │────▶│ PostgreSQL  │
│  Frontend   │◀────│   Backend   │◀────│  (CRUD)     │
└─────────────┘     └──────┬──────┘     └─────────────┘
                           │
                           │ Embedding Pipeline
                           ▼
                    ┌─────────────┐
                    │   Qdrant    │
                    │ (Vectors)   │
                    └─────────────┘
```

**Flows:**

| Action | Data Flow | Async/Sync |
|--------|-----------|------------|
| Create Incident | Frontend → API → PostgreSQL → Queue embed | Partially async |
| Full-text Search | Frontend → API → PostgreSQL | Sync |
| Semantic Search | Frontend → API → Qdrant | Sync |
| Graph Search | Frontend → API → PostgreSQL CTE | Sync |
| Generate Embedding | Background job → Qdrant | Async |

**Complexity:** MEDIUM

---

### 3.3 Search Orchestration (Unified Search)

**Requirement:** FR-SCH-012 — "Search is unified — single search bar runs full-text, semantic, and graph search simultaneously, merges and ranks results by combined relevance."

**Approach Options:**

| Option | Pros | Cons |
|--------|------|------|
| **Parallel Fetch** | Fastest (run all searches concurrently) | Complexity in merging |
| **Sequential** | Simple, easy to debug | Slower (sum of all latencies) |
| **Cached Results** | Fast repeat searches | Stale data risk |

**Recommended: Parallel Fetch with Timeout**

```go
// Pseudocode for unified search
func UnifiedSearch(ctx context.Context, query string) ([]SearchResult, error) {
    ctx, cancel := context.WithTimeout(ctx, 1.8*time.Second)
    defer cancel()

    var wg sync.WaitGroup
    resultsCh := make(chan SearchResult, 100)

    // Run searches in parallel with timeout
    wg.Add(3)
    go func() { defer wg.Done(); fullTextSearch(ctx, query, resultsCh) }()
    go func() { defer wg.Done(); semanticSearch(ctx, query, resultsCh) }()
    go func() { defer wg.Done(); graphSearch(ctx, query, resultsCh) }()

    go func() { wg.Wait(); close(resultsCh) }()

    return mergeAndRank(resultsCh), nil
}
```

**Ranking Algorithm Suggestion:**

```
FinalScore = (0.40 × SemanticScore) + (0.40 × FullTextScore) + (0.20 × GraphScore)
```

Where scores are normalized to 0.0–1.0 range.

**Complexity:** MEDIUM-HIGH

---

## 4. Technical Risks & Mitigations

### Risk 1: Embedding Pipeline Complexity

| Attribute | Value |
|-----------|-------|
| **Severity** | Medium |
| **Probability** | High |
| **Impact** | Semantic search may return stale/nil results |

**Description:** Embeddings must be generated and stored in Qdrant when incidents are created or updated. If this sync fails, semantic search won't find recent incidents.

**Mitigation:**
```go
// Option A: Synchronous embedding on write
func CreateIncident(c *gin.Context) {
    incident := parseIncident(c)
    
    // Save to PostgreSQL
    db.Create(&incident)
    
    // Generate and store embedding (blocking)
    embedding := generateEmbedding(incident.Description)
    qdrant.Upsert(incident.ID, embedding)
    
    c.JSON(201, incident)
}

// Option B: Event-driven async (recommended for scale)
func CreateIncident(c *gin.Context) {
    incident := parseIncident(c)
    db.Create(&incident)
    
    // Publish event for background processing
    publishEvent("incident.created", incident)
    
    c.JSON(201, incident)
}

// Background worker
func EmbeddingWorker() {
    for event := range eventChannel {
        if event.Type == "incident.created" {
            embedding := generateEmbedding(event.Incident.Description)
            qdrant.Upsert(event.Incident.ID, embedding)
        }
    }
}
```

**Recommendation:** Use synchronous embedding for MVP (simpler), migrate to async queue (RabbitMQ/Redis) for production scale.

---

### Risk 2: PostgreSQL ↔ Vector DB Synchronization

| Attribute | Value |
|-----------|-------|
| **Severity** | Medium |
| **Probability** | Medium |
| **Impact** | Data inconsistency, missing search results |

**Description:** If an incident is deleted from PostgreSQL but its embedding remains in Qdrant (or vice versa), search results may reference non-existent records.

**Mitigation:**

```go
// 1. Soft delete in PostgreSQL (recommended)
type Incident struct {
    DeletedAt *time.Time `json:"deleted_at"` // NULL = not deleted
}

// 2. Cascade delete to Qdrant
func DeleteIncident(id uuid.UUID) error {
    // Delete from PostgreSQL
    db.Where("id = ?", id).Delete(&Incident{})
    
    // Delete from Qdrant
    qdrant.Delete(id)
    
    return nil
}

// 3. Periodic reconciliation job (weekly)
func ReconcileDBs() {
    pgIDs := db.GetAllNonDeletedIDs()
    qdrantIDs := qdrant.GetAllIDs()
    
    orphaned := qdrantIDs - pgIDs
    for _, id := range orphaned {
        qdrant.Delete(id)
    }
}
```

---

### Risk 3: Embedding Model Availability

| Attribute | Value |
|-----------|-------|
| **Severity** | High |
| **Probability** | Medium |
| **Impact** | Complete feature failure |

**Description:** If using OpenAI embeddings:
- API key issues
- Rate limits
- Service downtime
- Cost accumulation

**Mitigation:**

| Option | Cost | Quality | Setup | Recommendation |
|--------|------|---------|-------|----------------|
| OpenAI text-embedding-3-small | ~$0.02/1K tokens | High | Easy | **MVP default** |
| OpenAI text-embedding-3-large | ~$0.13/1K tokens | Highest | Easy | If quality critical |
| Ollama (local) | Free | Good | Medium | Production alternative |
| Nomic Embed Text | Free | Good | Medium | Open source option |

**Recommendation for MVP:**
```go
// Configurable embedding provider
type Embedder interface {
    GenerateEmbedding(text string) ([]float32, error)
}

// Supports multiple backends
type OpenAIEmbedder struct { /* ... */ }
type OllamaEmbedder struct { /* ... */ }

// Selected via environment variable
EMBEDDING_PROVIDER=openai  // or "ollama"
```

---

### Risk 4: Performance Under Load

| Attribute | Value |
|-----------|-------|
| **Severity** | Medium |
| **Probability** | Low (MVP scale) |
| **Impact** | Search latency exceeds 2-second SLA |

**Description:** Unified search running 3 queries may exceed performance requirements.

**Mitigation:**
1. **Parallel execution** with context timeout
2. **Result caching** for repeated queries
3. **Database indexes** on frequently filtered columns
4. **Pagination** — limit result set before merging

```go
// Performance safeguards
const (
    MaxSearchResultsPerSource = 50
    MaxUnifiedResults = 100
    SearchTimeout = 1.8 * time.Second
)
```

---

### Risk 5: API Contract Drift

| Attribute | Value |
|-----------|-------|
| **Severity** | Low-Medium |
| **Probability** | Medium |
| **Impact** | Frontend-backend integration issues |

**Description:** Without clear API contracts, frontend and backend may evolve independently, causing breaking changes.

**Mitigation:**
1. Define OpenAPI 3.0 specification
2. Generate TypeScript types from spec
3. Use contract testing (optional for small team)

---

## 5. Dependencies

### 5.1 External Services

| Service | Purpose | Alternatives | Notes |
|---------|---------|---------------|-------|
| **OpenAI API** | Text embeddings | Ollama, Nomic | Configurable via env var |
| **Qdrant Cloud** OR self-hosted | Vector storage | Weaviate, pgvector | Self-hosted recommended for MVP |
| **PostgreSQL 16+** | Primary database | N/A | Use Alpine image for smaller footprint |

### 5.2 Third-Party Libraries

#### Go Backend

| Library | Version | Purpose | License |
|---------|---------|---------|---------|
| `go-chi/chi` | v5 | HTTP router | MIT |
| `jackc/pgx/v5` | v5 | PostgreSQL driver | MIT |
| `qdrant/qdrant-go` | latest | Qdrant client | Apache 2.0 |
| `golang-jwt/jwt` | v5 | JWT authentication | BSD |
| `golang-migrate/migrate` | v4 | Database migrations | Apache 2.0 |
| `google/uuid` | v1 | UUID generation | BSD |

#### Next.js Frontend

| Library | Version | Purpose | License |
|---------|---------|---------|---------|
| `next` | 14+ | Framework | Vercel |
| `typescript` | 5+ | Type safety | Apache 2.0 |
| `tailwindcss` | 3+ | Styling | MIT |
| `shadcn/ui` | latest | UI components | MIT |
| `react-hook-form` | 7+ | Form handling | MIT |
| `zod` | 3+ | Schema validation | MIT |
| `tanstack-query` | 5+ | Data fetching | MIT |

### 5.3 Infrastructure Requirements

| Component | Minimum | Recommended | Notes |
|-----------|---------|-------------|-------|
| **CPU** | 2 cores | 4 cores | For embedding generation |
| **RAM** | 4 GB | 8 GB | PostgreSQL + Qdrant |
| **Disk** | 20 GB | 50 GB | Data + logs |
| **Network** | 10 Mbps | 100 Mbps | API calls + embedding API |

**Docker Compose Resource Estimates:**
```yaml
services:
  frontend:      # ~200MB RAM, minimal CPU
  backend:      # ~100MB RAM, moderate CPU
  db:           # ~300MB RAM, disk I/O
  qdrant:       # ~500MB RAM, CPU for indexing
```

---

## 6. Integration Challenges

### 6.1 PostgreSQL ↔ Vector DB Sync

| Challenge | Details | Solution |
|-----------|---------|----------|
| **Initial sync** | Existing incidents need embeddings | Run one-time migration script |
| **Update sync** | Modified incidents need re-embedding | Trigger on update |
| **Delete sync** | Removing incident must remove embedding | Cascade delete |
| **Failure handling** | Embedding generation may fail | Retry queue + dead letter |
| **Consistency** | May be slight lag | Accept eventual consistency for MVP |

**Implementation Decision Tree:**

```
New Incident Created
        │
        ▼
┌───────────────────┐
│ Save to PostgreSQL│
└─────────┬─────────┘
          │
          ▼
┌───────────────────┐
│ Generate Embedding│
└─────────┬─────────┘
          │
     ┌────┴────┐
     │ Success │
     └────┬────┘
          │
          ▼
┌───────────────────┐
│ Store in Qdrant   │
└───────────────────┘
          │
     ┌────┴────┐
     │ Failure │
     └────┬────┘
          │
          ▼
┌───────────────────┐
│ Log error, retry  │
│ (eventual retry)  │
└───────────────────┘
```

### 6.2 Go ↔ Next.js API Contract

**Challenge:** Ensuring frontend and backend stay synchronized.

**Recommended Approach:**

1. **Backend-first:** Define API endpoints explicitly
2. **TypeScript types:** Generate from backend response structures
3. **API versioning:** `/api/v1/` prefix for future compatibility

**API Endpoint Summary:**

```
Authentication:
  POST /api/auth/login
  POST /api/auth/logout
  GET  /api/auth/me

Incidents:
  GET    /api/incidents
  POST   /api/incidents
  GET    /api/incidents/:id
  PUT    /api/incidents/:id
  DELETE /api/incidents/:id

Search:
  GET /api/search              # Unified search
  GET /api/search/fulltext
  GET /api/search/semantic
  GET /api/search/skills
  GET /api/search/related/:id

Skills:
  GET    /api/skills
  POST   /api/skills
  GET    /api/skills/:id
  PUT    /api/skills/:id
  DELETE /api/skills/:id
  POST   /api/skills/from-incident/:id
  POST   /api/incidents/:id/skills
  DELETE /api/incidents/:id/skills/:skillId
```

### 6.3 Embedding Pipeline

```
┌─────────────────────────────────────────────────────────────────┐
│                    Embedding Pipeline                            │
│                                                                  │
│  ┌──────────┐    ┌──────────────┐    ┌─────────┐    ┌─────────┐ │
│  │ Text     │───▶│ Chunking     │───▶│ Embed   │───▶│ Store   │ │
│  │ (raw)    │    │ (if needed) │    │ Model   │    │ Qdrant  │ │
│  └──────────┘    └──────────────┘    └─────────┘    └─────────┘ │
│                                                                  │
│  Chunking: Split long text into manageable pieces               │
│  Embedding: Generate vector representation                       │
│  Storage: Upsert to Qdrant collection                           │
└─────────────────────────────────────────────────────────────────┘
```

**Key Decisions:**

| Decision | Option | Recommendation |
|----------|--------|----------------|
| **Chunking** | None needed (incident descriptions are short) | No chunking for MVP |
| **Batch processing** | Single or batch | Single for simplicity |
| **Dimension** | 1536 (text-embedding-3-small) or 3072 (3-large) | 1536 (faster, cheaper) |
| **Index type** | HNSW (default) | HNSW — good for accuracy/speed |

---

## 7. Recommendations

### 7.1 MVP Scope Adjustments

**Consider removing from initial MVP:**

| Item | Reason | Alternative |
|------|--------|-------------|
| Graph search complexity | Recursive CTEs are complex | Implement basic tag/service filtering instead |
| Async embedding queue | Adds infrastructure complexity | Use synchronous embedding, accept blocking |
| Periodic reconciliation | Can be added post-MVP | Manual cleanup if needed |

**Recommended MVP Scope:**

| Feature | Priority | Notes |
|---------|----------|-------|
| Authentication | P0 | Session-based, bcrypt |
| Incident CRUD | P0 | Core functionality |
| Full-text search | P0 | PostgreSQL TSVECTOR |
| Semantic search | P1 | With sync embedding |
| Skills CRUD | P1 | With linking |
| Unified search | P1 | Merge full-text + semantic |
| AI suggestions | P2 | Can be Phase 2 |

### 7.2 Technical Approach by Component

#### Frontend (Next.js)
- **App Router** with Route Handlers for API calls
- **Server Components** for data fetching (reduce client JS)
- **Client Components** only for interactive forms
- **shadcn/ui** for consistent UI components
- **TanStack Query** for client-side data caching

#### Backend (Go)
- **go-chi** for HTTP routing
- **pgx** for PostgreSQL with connection pooling
- **Qdrant Go SDK** for vector operations
- **JWT** for session management
- **golang-migrate** for schema migrations

#### Database (PostgreSQL)
- **TSVECTOR** column as generated column
- **GIN indexes** on search_vector and tags
- **B-tree indexes** on timestamp, service, status, priority
- **Soft deletes** (deleted_at column) for data safety

#### Vector DB (Qdrant)
- **Collection:** `incidents` with payload for filtering
- **Vector dimension:** 1536 (text-embedding-3-small)
- **HNSW index** with default parameters
- **OnDelete:** Cascade when incident deleted

### 7.3 Build Order / Priority

```
Phase 1: Foundation
─────────────────────────────────────────────
Week 1  │ Project setup (Next.js, Go, Docker)
        │ PostgreSQL schema & migrations
        │ Basic CRUD for incidents
        │ Simple authentication

Week 2  │ Full-text search (PostgreSQL TSVECTOR)
        │ Incident list with filtering & pagination
        │ Basic UI polish

Phase 2: Search & Intelligence
─────────────────────────────────────────────
Week 3  │ Qdrant setup & embedding pipeline
        │ Semantic search implementation
        │ Unified search orchestration

Week 4  │ Skills CRUD
        │ Skill-incident linking
        │ AI suggestions for skill creation

Phase 3: Polish & Production
─────────────────────────────────────────────
Week 5  │ Error handling & logging
        │ Performance optimization
        │ Docker Compose production config
        │ Documentation
```

---

## 8. Conclusion

### Feasibility Verdict

**The Incident Dashboard project is FEASIBLE** with the proposed tech stack.

| Assessment Area | Status | Notes |
|-----------------|--------|-------|
| Tech Stack | **APPROVED** | All components are mature and suitable |
| Architecture | **APPROVED** | Standard patterns, manageable complexity |
| Technical Risks | **MITIGATABLE** | All identified risks have proposed solutions |
| Dependencies | **MANAGEABLE** | Well-supported libraries and services |
| Integration | **ACHIEVABLE** | Clear patterns for all integration points |

### Key Success Factors

1. **Start simple:** Begin with synchronous embedding, add async queue later
2. **Focus on search quality:** This is the core differentiator
3. **Incremental testing:** Test search relevance early and often
4. **Document decisions:** Record trade-offs in ADR format

### Open Questions (for Product Owner)

1. **Embedding model final selection:** OpenAI vs local (affects infrastructure)
2. **Initial admin user:** Auto-create on first run or manual setup script?
3. **User registration:** Open signup or invite-only?
4. **Backup strategy:** PostgreSQL + Qdrant backup frequency?

### Next Steps

1. **PO:** Review and approve scope adjustments
2. **SA:** Create Architecture Decision Records (ADRs)
3. **Tech Lead:** Create technical implementation plan
4. **Team:** Begin Phase 1 development

---

*End of Technical Feasibility Study*