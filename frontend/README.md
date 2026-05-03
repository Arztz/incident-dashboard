# Incident Dashboard Frontend

A Next.js 14 frontend application for the AI-powered incident management system.

## Tech Stack

- **Framework:** Next.js 14 (App Router)
- **Language:** TypeScript
- **Styling:** Tailwind CSS
- **State Management:** Zustand
- **Server State:** TanStack Query (React Query)
- **Forms:** React Hook Form + Zod
- **Icons:** Lucide React
- **Date Utilities:** date-fns

## Getting Started

### Prerequisites

- Node.js 18+
- npm or yarn

### Installation

1. Install dependencies:

```bash
npm install
```

2. Copy the environment file:

```bash
cp .env.local.example .env.local
```

3. Update `.env.local` with your API configuration.

4. Start the development server:

```bash
npm run dev
```

Open [http://localhost:3000](http://localhost:3000) with your browser to see the result.

## Project Structure

```
frontend/
├── app/                    # Next.js App Router pages
│   ├── (auth)/            # Auth group (login, etc.)
│   ├── (dashboard)/       # Dashboard group
│   │   ├── incidents/     # Incidents page
│   │   └── skills/        # Skills page
│   ├── api/               # API routes (if needed)
│   ├── layout.tsx         # Root layout
│   ├── page.tsx           # Home page
│   └── globals.css        # Global styles + CSS variables
├── components/
│   ├── ui/                # Reusable UI components
│   └── layout/            # Layout components
├── hooks/                 # Custom React hooks
├── lib/                   # Utilities, API client, stores
├── types/                 # TypeScript type definitions
└── public/                # Static assets
```

## Available Scripts

- `npm run dev` - Start development server
- `npm run build` - Build for production
- `npm run start` - Start production server
- `npm run lint` - Run ESLint

## Design System

The frontend uses a comprehensive design system based on the specifications in `docs/design-spec.md`. Key features include:

- **Color System:** Status colors (open/investigating/resolved), priority colors, severity colors
- **Typography:** Inter font family with a consistent scale
- **Spacing:** 4px base unit system
- **Components:** Button, Card, Badge, Input, Select, Alert, etc.

## Environment Variables

| Variable | Description |
|----------|-------------|
| `NEXT_PUBLIC_API_URL` | Backend API URL (default: http://localhost:8080/api) |
| `GOOGLE_CLIENT_ID` | Google OAuth client ID |
| `GOOGLE_CLIENT_SECRET` | Google OAuth client secret |
| `NEXT_PUBLIC_ENABLE_DEBUG_MODE` | Enable debug mode |

## Learn More

- [Next.js Documentation](https://nextjs.org/docs)
- [Tailwind CSS Documentation](https://tailwindcss.com/docs)
- [TanStack Query Documentation](https://tanstack.com/query/latest)
- [Zustand Documentation](https://zustand.docs.pmnd.rs/)