# UX Senior Agent Memory

**Agent:** Senior UX Specialist (The Experience Architect)
**Last Updated:** 2026-05-02

## Project Overview

- **Project:** Incident Dashboard - Internal DevOps Tool
- **Target Users:** Small team of 2-5 DevOps engineers
- **Core Objective:** Fast search first, knowledge capture, analytics

## Key Design Decisions

### Color System
- Primary: `#2563eb` (blue)
- Status: Open=red, Investigating=amber, Resolved=green
- Priority: Urgent=red, Normal=gray
- Dark mode required (engineers work late)

### Typography
- Font: Inter (sans), JetBrains Mono (code)
- Heading: h1=30px bold, h2=24px semibold, etc.
- Body: 16px normal

### Component Library
- **Recommendation:** shadcn/ui with Tailwind CSS
- Copy-paste ownership, Radix primitives for accessibility
- Dark mode via next-themes

### Key UX Patterns
- Command palette style search (Cmd+K)
- Tabbed search results (All, Incidents, Skills)
- Collapsible sidebar (64px collapsed, 250px expanded)
- Skeleton loading for all data views
- Toast notifications for feedback

## Files Created

1. **wireframes.md** - ASCII wireframes for all screens
   - Login, Dashboard, Incidents List, Add Form, Detail View, Search, Skills Library, Skill Editor, Empty States

2. **design-spec.md** - Complete design specifications
   - Color system (CSS variables for light/dark)
   - Typography scale
   - Spacing system (4px base)
   - Component specs (Button, Input, Table, Badge, etc.)
   - Responsive breakpoints
   - Icon library (Lucide React recommended)

3. **component-list.md** - Detailed component inventory
   - 20 components documented
   - Props, states, accessibility notes
   - Complexity ratings (3 high, 7 medium, 10 low)

## Key Requirements from SRS

- Form completion in 2-5 minutes
- Search response under 2 seconds
- Support 10,000+ incidents
- Unified search (full-text + semantic + graph)
- AI skill suggestions for resolved incidents (50+ char resolution)

## References

- [feasibility-design.md](feasibility-design.md) - Technical feasibility assessment
- [srs.md](srs.md) - Complete SRS document
- [requirements.md](requirements.md) - User stories and requirements

## Status

**Phase 1:** Design documents complete. Ready for technical implementation.

**Next:** Create interactive prototypes or assist with UI development if needed.