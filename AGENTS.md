# Project Agent Knowledge Base

**Project:** Incident Dashboard  
**Location:** `/home/rut/Project/incident-dashboard`  
**Last Updated:** 2026-05-03

---

## 🎯 Project Overview

**Purpose:** Internal tool for DevOps engineers to log, search, and analyze incidents with built-in knowledge capture (Skills) and analytics.

**Target Users:** 2-5 DevOps engineers per deployment

**Core Features:**
- Incident CRUD with status workflow (open → investigating → resolved)
- Unified Search: Full-text (PostgreSQL TSVECTOR) + Semantic (Qdrant) + Graph (recursive CTEs)
- Skills knowledge base with AI suggestions
- Dashboard analytics (Phase 2)

---

## 🏗️ Tech Stack

| Layer | Technology |
|-------|------------|
| **Frontend** | Next.js 14+ (App Router), TypeScript, Tailwind CSS, shadcn/ui |
| **Backend** | Go with chi router |
| **Primary DB** | PostgreSQL |
| **Vector DB** | Qdrant |
| **State** | TanStack Query + Zustand |
| **Forms** | React Hook Form + Zod |
| **Auth** | Google OAuth with session cookies |

---

## 📚 Documentation Map

| Document | Purpose | Author |
|----------|---------|--------|
| `docs/requirements.md` | User stories, data models, API specs, acceptance criteria | Rut (DevOps) |
| `docs/srs.md` | IEEE 830 compliant specification | Rut (PO) |
| `docs/design-spec.md` | Colors, typography, spacing, component specs | Design Team |
| `docs/component-list.md` | 36 components with complexity ratings | Design Team |
| `docs/wireframes.md` | ASCII mockups for all screens | Design Team |
| `docs/implementation-plan.md` | 5-week sprint breakdown (~290h), task list | Tech Lead |
| `docs/feasibility-technical.md` | Tech viability, risks, unified search approach | System Architect |
| `docs/feasibility-design.md` | UI complexity, tool recommendations | UX/UI Design |
| `docs/feasibility-summary.md` | Final verdict (YELLOW), scope adjustments | Tech Lead |

---

## 👥 Team Roles & Delegation

```
orchestrator (you)
├── tech-lead → [backend-lead, frontend-lead, ux-ui-lead]
│   ├── backend-lead → backend-senior → [backend-junior-a, backend-junior-b]
│   ├── frontend-lead → frontend-senior → [frontend-junior-a, frontend-junior-b]
│   └── ux-ui-lead → [ux-senior, ui-senior]
├── po → [ba-senior, qa-lead]
│   ├── ba-senior → [ba-junior-a, ba-junior-b]
│   └── qa-lead → qa-senior → [qa-tester-a, qa-tester-b]
├── bu → [business-strategy, bi-lead, data-analysis-lead, knowledge-manager]
│   ├── bi-lead → bi-developer-senior
│   ├── data-analysis-lead → data-analyst-senior
│   └── knowledge-manager
└── infra-lead → [devops-lead, sre-lead, dba-lead, cloud-engineer-lead]
    ├── devops-lead → devops-senior
    ├── sre-lead → [sre-senior, app-support]
    ├── dba-lead → [dba-senior-a, dba-senior-b]
    └── cloud-engineer-lead → cloud-engineer-senior
```

---

## 📦 Project Structure

```
incident-dashboard/
├── frontend/              # Next.js app
│   ├── app/              # App Router pages
│   ├── components/       # UI components (shadcn/ui based)
│   ├── lib/              # Utilities, API client
│   └── hooks/            # Custom React hooks
├── backend/              # Go API
│   ├── cmd/server/       # Main entry point
│   ├── internal/
│   │   ├── handlers/    # HTTP handlers
│   │   ├── models/      # Data models
│   │   ├── repository/  # Database access
│   │   └── services/    # Business logic
│   └── migrations/      # SQL migrations
├── docs/                 # All project documentation
├── docker-compose.yml
└── AGENTS.md            # This file
```

---

## 🔑 Key Technical Decisions

| Decision | Resolution |
|----------|------------|
| **Embedding model** | Hybrid: OpenAI for prod, Ollama for dev |
| **User registration** | Google OAuth only, first to register becomes admin |
| **Backup strategy** | Docker volume snapshots |
| **Skill template** | Flexible markdown (not enforced) |
| **AI suggestions** | Resolution-based only, severity NOT used |
| **Git workflow** | GitHub Flow (develop + feature branches) |

---

## 🔍 Unified Search Architecture

**Scoring Formula:** `40% semantic + 40% full-text + 20% graph`

```
┌─────────────────────────────────────────────────────────┐
│                     Unified Search                       │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  │
│  │   Qdrant     │  │  PostgreSQL  │  │  PostgreSQL  │  │
│  │  (Semantic)  │  │  (Full-text) │  │  (Graph)     │  │
│  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘  │
│         │                 │                 │           │
│         └─────────────────┼─────────────────┘           │
│                           ▼                             │
│                  ┌─────────────────┐                    │
│                  │  Merge & Rank   │                    │
│                  │  (timeout: 2s)   │                    │
│                  └────────┬────────┘                    │
└───────────────────────────┼─────────────────────────────┘
```

---

## ✅ Definition of Done

- [ ] Code compiles and lints pass
- [ ] Unit tests written and passing
- [ ] Feature works as specified in requirements
- [ ] No breaking changes to existing features
- [ ] Documentation updated (if applicable)

---

## 📋 Phase 2 Candidates (Deferred)

- Dashboard analytics with charts
- iFrame embedding capability
- External integrations (Slack notifications, etc.)

---

## 🎨 Design System

### Colors (CSS Variables)

**Status Colors:**
- `open`: `--color-open` (blue)
- `investigating`: `--color-investigating` (yellow)
- `resolved`: `--color-resolved` (green)

**Priority Colors:**
- `urgent`: `--color-urgent` (red)
- `normal`: `--color-normal` (gray)

**Severity Colors:**
- `critical`, `high`, `medium`, `low`

### Typography
- Font: Inter (body), JetBrains Mono (code)
- Scale: text-xs (12px) through text-4xl (36px)

### Spacing
- Base unit: 4px
- Scale: 4, 8, 12, 16, 24, 32, 48, 64px

---

## 📝 Naming Conventions

| Entity | Pattern | Example |
|--------|---------|---------|
| Components | PascalCase | `IncidentTable.tsx` |
| Utilities | camelCase | `formatDate.ts` |
| Database tables | snake_case | `incident_skills` |
| API endpoints | kebab-case | `/api/incidents/:id` |
| Env variables | SCREAMING_SNAKE | `DATABASE_URL` |

---

## 🚀 Quick Start

```bash
# Backend
cd backend && go run cmd/server/main.go

# Frontend
cd frontend && npm run dev

# Docker Compose
docker-compose up -d
```

---

## 📞 Agent Guidelines

1. **Always reference `docs/`** before implementing features
2. **Follow the design-spec.md** for colors, spacing, and component specs
3. **Use the implementation-plan.md** for task breakdown and estimates
4. **Check feasibility-summary.md** for approved architecture decisions
5. **Write tests** for any new functionality
6. **Update docs** if implementation diverges from specs

---

*This file is auto-generated from `docs/` analysis. Update manually if docs change.*