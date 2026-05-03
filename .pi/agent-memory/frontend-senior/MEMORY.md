---
name: incident-dashboard-frontend
description: Next.js 14 frontend for incident-dashboard project
type: project
---

# Incident Dashboard Frontend

## Project Location
`/home/rut/Project/incident-dashboard/frontend`

## Tech Stack
- **Next.js 14** (App Router)
- **TypeScript**
- **Tailwind CSS** with design tokens from `docs/design-spec.md`
- **Zustand** for state management (useUIStore)
- **TanStack Query** for server state
- **React Hook Form + Zod** for forms
- **Lucide React** for icons
- **date-fns** for date utilities

## Directory Structure
```
frontend/
├── app/
│   ├── (auth)/login/        # Login page
│   ├── (dashboard)/         # Dashboard routes
│   │   ├── incidents/       # Incidents page
│   │   ├── skills/          # Skills page
│   │   └── layout.tsx       # Dashboard layout with sidebar
│   ├── layout.tsx           # Root layout
│   ├── error.tsx           # Error page
│   └── global-error.tsx    # Global error boundary
├── components/
│   ├── ui/                  # UI components
│   │   ├── empty-state.tsx  # Reusable empty state
│   │   ├── toast.tsx        # Toast system
│   │   ├── toaster.tsx      # Toast renderer
│   │   ├── confirm-dialog.tsx  # Confirmation dialog
│   │   ├── resolution-dialog.tsx  # Resolution required modal
│   │   ├── error-boundary.tsx  # Error boundary component
│   │   ├── error-fallback.tsx  # Error fallback UI
│   │   └── theme-toggle.tsx   # Theme toggle button
│   ├── layout/              # Sidebar, Header, PageContainer
│   └── skills/              # Skill components
├── hooks/                   # Custom hooks
│   ├── use-toast.ts        # Toast hook
│   └── use-auth.ts         # Auth hooks
├── lib/
│   └── store.ts            # Zustand stores (Auth, UI, Theme)
└── types/                   # TypeScript definitions
```

## Key Features
- Design system with status colors (open/investigating/resolved)
- Priority colors (urgent/normal)
- Severity colors (critical/high/medium/low)
- Semantic colors (success/warning/error/info)
- Dark mode support (via CSS variables, toggles in Header)

## Sprint 5 Components Created

### S5-2: Resolution Required Prompt
- `components/ui/resolution-dialog.tsx` - Modal requiring 20+ char resolution when resolving incidents
- Used in incident detail page

### S5-3/S5-4: EmptyState Component
- `components/ui/empty-state.tsx` - Reusable empty state with icon, title, description, actions
- Used in incidents list, skills library, search results
- Props: icon, title, description, actionButton, secondaryAction

### S5-5: Toast Notifications
- `components/ui/toaster.tsx` - Toast notification system (success/error/warning/info)
- `components/ui/toast.tsx` - Re-exports for convenience
- `hooks/use-toast.ts` - useToast hook for triggering toasts
- `lib/store.ts` - Toast state in useUIStore
- Auto-dismiss after 5 seconds, stacked display

### S5-6: Loading Skeletons
- Enhanced skeletons in incidents list page
- Enhanced skeletons in skills library page  
- Enhanced skeletons in incident detail page
- Skill detail page skeleton improvements

### S5-7: ConfirmDialog
- `components/ui/confirm-dialog.tsx` - Reusable confirmation dialog
- Props: title, description, confirmLabel, cancelLabel, destructive, isLoading
- Used for delete actions

### S5-8: Dark Mode Toggle
- Theme toggle button in Header component
- Theme state managed in useUIStore
- Persisted in localStorage (client-side)
- Supports light/dark/system preference
- Inline script in layout.tsx prevents flash

### S5-9: Error Boundaries
- `components/ui/error-boundary.tsx` - Class-based ErrorBoundary component
- `components/ui/error-fallback.tsx` - Reusable error fallback UI
- `app/error.tsx` - Route-level error page
- `app/global-error.tsx` - Global error boundary

### S5-10: Responsive Design
- Sidebar: Collapsible via toggle button
- Tables: Horizontal scroll support
- Modals: Responsive sizing
- Forms: Stack inputs on mobile

## Available Commands
- `npm run dev` - Start development server
- `npm run build` - Build for production
- `npx tsc --noEmit` - Type check

## Environment Variables
See `.env.local.example`:
- `NEXT_PUBLIC_API_URL`
- `GOOGLE_CLIENT_ID`
- `GOOGLE_CLIENT_SECRET`

## Build Status
✅ TypeScript compiles without errors
✅ Next.js build succeeds
✅ Dev server runs on port 3000

## Notes
- Theme initialization uses inline script to prevent flash
- Zustand store without persist middleware for SSR compatibility
- Toast auto-dismiss handled in toast component
- Error boundaries wrap dashboard layout
- `components/layout/index.ts` exports all layout components