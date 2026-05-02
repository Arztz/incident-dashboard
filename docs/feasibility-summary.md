# Incident Dashboard — Feasibility Summary

**Version:** 1.0  
**Date:** 2026-05-02  
**Author:** Tech Lead  
**Status:** APPROVED WITH CONDITIONS

---

## Table of Contents

1. [Executive Summary](#1-executive-summary)
2. [High-Risk Items](#2-high-risk-items)
3. [Scope Adjustments](#3-scope-adjustments)
4. [Technical Approach Recommendations](#4-technical-approach-recommendations)
5. [Action Items](#5-action-items)
6. [Appendix: SA/UX Integration Notes](#6-appendix-saux-integration-notes)

---

## 1. Executive Summary

### Overall Feasibility Verdict: 🟡 **YELLOW** (Conditionally Feasible)

The Incident Dashboard MVP is achievable within reasonable risk, but requires careful architectural decisions and phased implementation. Key challenges center on the unified search design and vector database integration.

### Key Findings Summary

| Category | Assessment | Notes |
|----------|------------|-------|
| **Architecture** | ✅ Feasible | Next.js + Go + PostgreSQL + Vector DB is a proven stack |
| **Unified Search** | ⚠️ Complex | Requires merging 3 search paradigms (full-text, semantic, graph) |
| **Vector DB Integration** | ⚠️ Risky | Embedding sync adds complexity and latency |
| **AI Features** | ⚠️ Dependent | AI suggestions depend on working vector search |
| **Phase 2 Features** | ⚠️ Out of Scope | iFrame, Dashboard, External Integrations deferred |

### Complexity Rating

```
Technical Complexity: ████████░░ 8/10
Time to MVP: ██████░░░░ 6/10  
Risk Level: ██████░░░░ 6/10
```

---

## 2. High-Risk Items

### 2.1 Unified Search Design

| Attribute | Details |
|-----------|---------|
| **Risk Level** | 🔴 MEDIUM-HIGH |
| **Description** | Merging results from full-text (PostgreSQL), semantic (Qdrant), and graph (recursive CTE) search into a coherent ranked list is technically challenging. Each returns different relevance scores and formats. |
| **Required Mitigations** | 1. Define a weighted scoring formula: `combined_score = (0.4 × ft_score) + (0.4 × sem_score) + (0.2 × graph_score)`<br>2. Normalize scores to 0-1 range per source<br>3. Implement caching for frequent queries<br>4. Add pagination at unified search level |
| **Go/No-go Recommendation** | ✅ **GO** with MVP scope: Start with full-text + semantic only; graph search as Phase 1.5 |

### 2.2 Vector Database Integration & Embedding Sync

| Attribute | Details |
|-----------|---------|
| **Risk Level** | 🔴 MEDIUM-HIGH |
| **Description** | Embedding generation (OpenAI or local model) adds latency to write operations. Syncing embeddings when incidents/skills are updated is complex. Qdrant is an additional service to maintain. |
| **Required Mitigations** | 1. Use async background worker for embedding generation (message queue or goroutine pool)<br>2. Implement retry logic with exponential backoff<br>3. Add "embedding_status" field (pending/generating/ready/failed)<br>4. Provide fallback: if semantic search fails, show full-text results only |
| **Go/No-go Recommendation** | ✅ **GO** with resilience: Graceful degradation when vector DB is unavailable |

### 2.3 Embedding Model Selection

| Attribute | Details |
|-----------|---------|
| **Risk Level** | 🟡 MEDIUM |
| **Description** | OpenAI (cost, latency, privacy) vs Local (setup, hardware). Decision impacts architecture and user experience. |
| **Required Mitigations** | 1. Create abstraction layer (`EmbeddingService` interface)<br>2. Support both options via config<br>3. Default to OpenAI for MVP (fastest path)<br>4. Document local model setup for future |
| **Go/No-go Recommendation** | ✅ **GO** with abstraction: Build interface first, plug in OpenAI for MVP |

### 2.4 Go Backend Multi-Database Complexity

| Attribute | Details |
|-----------|---------|
| **Risk Level** | 🟡 MEDIUM |
| **Description** | Coordinating queries across PostgreSQL (relational) and Qdrant (vector) requires careful transaction and connection management. |
| **Required Mitigations** | 1. Use connection pooling (pgx/pgxpool)<br>2. Document transaction patterns in ADR<br>3. Create service layer to abstract DB access<br>4. Implement health checks for both databases |
| **Go/No-go Recommendation** | ✅ **GO** with patterns: Define clear architecture patterns before coding |

---

## 3. Scope Adjustments

### 3.1 Defer to Phase 2

The following requirements should be moved to Phase 2 to reduce MVP complexity:

| ID | Requirement | Reason |
|----|-------------|--------|
| DSH-001 | Incident frequency chart | Dashboard UI complexity |
| DSH-002 | Top affected services | Dashboard UI complexity |
| DSH-003 | Recurring incident detection | Analytics algorithm complexity |
| DSH-004 | Team workload metrics | Need user auth refinement first |
| EMB-001 | iFrame panel embedding | UI complexity, can be manual URL links for MVP |
| EMB-002 | Panel URL configuration | UI complexity |
| — | Kubernetes API integration | External service complexity |
| — | Slack/Teams notifications | External service complexity |
| — | PagerDuty import | External service complexity |

### 3.2 MVP Refinements

| Change | From | To | Rationale |
|--------|------|-----|-----------|
| **Unified Search Scope** | Full-text + Semantic + Graph | Full-text + Semantic | Graph search via recursive CTE adds significant complexity |
| **Search Result Merging** | Complex weighted scoring | Simple hybrid (show both types) | Faster to implement, still useful |
| **AI Suggestions** | Real-time + pattern matching | Resolution-based only (FR-SKL-007) | Reduce dependency on vector DB during MVP |
| **Graph Traversal** | Recursive incident→skill→incident | Simple linked incidents only | Defer complex graph traversal |

### 3.3 Phase 1.5 Candidates (Post-MVP)

Once MVP is stable, consider adding:
- Graph search with recursive CTE
- Dashboard charts (recharts/visx)
- iFrame panel management
- Advanced analytics

---

## 4. Technical Approach Recommendations

### 4.1 Approved Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    Next.js 14 Frontend                       │
│  - App Router + TypeScript                                  │
│  - Tailwind CSS + shadcn/ui                                  │
│  - Zustand (state) + React Query (server state)             │
│  - Client-side components (no SSR complexity)                │
└─────────────────────────────────────────────────────────────┘
                              │ REST API
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                     Go Backend (chi)                         │
│  - Handlers → Services → Repositories                       │
│  - Middleware: auth, logging, error handling                 │
│  - Graceful shutdown                                         │
└─────────────────────────────────────────────────────────────┘
          │                           │
          ▼                           ▼
    ┌─────────────┐            ┌─────────────┐
    │ PostgreSQL  │            │   Qdrant    │
    │ - incidents │            │ - embeddings│
    │ - users     │            │             │
    │ - skills    │            │             │
    └─────────────┘            └─────────────┘
```

### 4.2 Build Order (Critical Path)

```
Week 1: Foundation
├── Project scaffold (Next.js + Go structure)
├── Docker Compose setup
├── PostgreSQL schema + migrations
└── Basic auth endpoints

Week 2: Core CRUD
├── Incident CRUD (create, list, view, update, delete)
├── Skill CRUD
├── Link/Link incident-skill
└── UI shell + navigation

Week 3: Search
├── PostgreSQL full-text search (TSVECTOR)
├── Qdrant setup + embedding service
├── Semantic search endpoint
└── Search UI

Week 4: Integration
├── Unified search (merged results)
├── AI suggestion service (resolution-based)
├── UI polish
└── Empty states + error handling

Week 5: Polish & Deploy
├── Final testing
├── Documentation
├── Health checks
└── Docker deployment verification
```

### 4.3 Critical Path Items

| Priority | Item | Blocking | Notes |
|----------|------|----------|-------|
| 🔴 CRITICAL | PostgreSQL schema + migrations | All CRUD | Must complete first |
| 🔴 CRITICAL | Embedding service abstraction | Semantic search | Build interface before implementation |
| 🔴 CRITICAL | Docker Compose networking | All services | Test early |
| 🟡 HIGH | Auth middleware | All protected endpoints | Next.js cookie + Go middleware |
| 🟡 HIGH | Vector DB health check | AI features | Must verify Qdrant is reachable |
| 🟢 MEDIUM | Caching layer | Search performance | Redis optional for MVP |

### 4.4 Technology Decisions

| Component | Decision | Rationale |
|-----------|-----------|-----------|
| **Backend Framework** | chi | Lightweight, idiomatic Go, excellent middleware support |
| **ORM/DB** | pgx/v2 | Mature, performant, connection pooling built-in |
| **Vector DB** | Qdrant | Rust-based, fast, good Go client, self-hosted |
| **Embeddings** | OpenAI text-embedding-3-small | Cost-effective, good quality, fast for MVP |
| **State Management** | Zustand | Simple, TypeScript-friendly, persistence optional |
| **UI Components** | shadcn/ui | Accessible, customizable, Tailwind-native |
| **Validation** | go-playground/validator | Industry standard for Go |

---

## 5. Action Items

### 5.1 Decisions Needed Before Implementation

| # | Decision | Owner | Target Date | Status |
|---|----------|-------|-------------|--------|
| 1 | Embedding model: OpenAI vs Local | Tech Lead | Day 1 | ✅ **Hybrid (OpenAI prod, local dev)** |
| 2 | User registration: Invite-only vs Open signup | Product | Day 1 | ✅ **Google OAuth** |
| 3 | Admin user: Auto-create on first run or manual | DevOps | Day 1 | ✅ **First to register becomes admin** |
| 4 | Backup strategy for vector DB | DevOps | Day 3 | ✅ **Volume snapshots** |

### 5.2 Dependencies to Resolve

| # | Dependency | Blocked Items | Notes |
|---|------------|---------------|-------|
| D1 | Embedding model decision | Semantic search, AI suggestions | Affects architecture |
| D2 | User auth flow | All authenticated endpoints | Simpler if invite-only |
| D3 | Vector DB backup | Production readiness | Qdrant has built-in backup, need to configure |
| D4 | OpenAI API key provision | Embedding generation | Need API key or local model setup |

### 5.3 Technical Pre-Work

| # | Task | Owner | Notes |
|---|------|-------|-------|
| T1 | Create ADR-001: Unified Search Architecture | Tech Lead | Document search scoring approach |
| T2 | Create ADR-002: Embedding Service Interface | Tech Lead | Abstract for OpenAI/Local flexibility |
| T3 | Set up development Docker Compose | DevOps | Test multi-service networking |
| T4 | Create Go project structure | Backend | handlers/services/repositories pattern |

---

## 6. Appendix: SA/UX Integration Notes

> **Note:** The SA feasibility report (`feasibility-technical.md`) and UX feasibility report (`feasibility-design.md`) were not available at time of writing. This summary is based on Tech Lead's independent analysis.

### Expected SA Inputs (when available)
- PostgreSQL performance benchmarks for 10K+ incidents
- Vector DB benchmark results (Qdrant vs Weaviate)
- Embedding latency analysis (OpenAI vs local model)
- Load test projections

### Expected UX Inputs (when available)
- Wireframe validation for complex search UI
- Empty state mockups
- Responsive design requirements
- Form UX patterns

### Integration Plan
Once SA and UX reports are received, this summary should be updated to:
1. Incorporate SA performance data into risk assessments
2. Align with UX navigation structure
3. Validate UI complexity estimates against technical constraints

---

## Document History

| Version | Date | Author | Changes |
|---------|------|--------|---------|
| 1.0 | 2026-05-02 | Tech Lead | Initial feasibility summary |

---

**Next Steps:**
1. Review and approve this summary
2. Resolve Action Items in Section 5
3. Begin project scaffold
4. Await SA/UX feasibility reports for refinement
