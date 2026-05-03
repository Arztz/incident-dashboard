# Incident Dashboard

An AI-powered incident management system for DevOps engineers to log, search, and analyze incidents with built-in knowledge capture and unified search across semantic, full-text, and graph-based data.

## Features

- **Incident Management** - Create, view, search, and resolve incidents with status workflow (open → investigating → resolved)
- **Unified Search** - Hybrid search combining semantic (Qdrant), full-text (PostgreSQL TSVECTOR), and graph relationships
- **Skills Knowledge Base** - Auto-suggest related skills from resolved incidents
- **AI Assistance** - Optional AI integration for OCR image analysis and smart suggestions
- **Analytics Dashboard** - Visual insights into incident trends, resolution times, and team performance
- **OAuth Authentication** - Secure Google OAuth integration with role-based access

## Tech Stack

| Layer | Technology |
|------|------------|
| **Frontend** | Next.js 14 (App Router), TypeScript, Tailwind CSS, shadcn/ui |
| **Backend** | Go with chi router |
| **Primary DB** | PostgreSQL 16+ |
| **Vector DB** | Qdrant |
| **Forms** | React Hook Form + Zod |
| **State** | TanStack Query + Zustand |
| **Auth** | Google OAuth |

## Prerequisites

- **Docker** 20.10+ and Docker Compose v2
- **Node.js** 18+ (for local frontend development)
- **Go** 1.21+ (for local backend development)
- **Git** for version control

## Quick Start

### 1. Clone the repository

```bash
git clone https://github.com/your-org/incident-dashboard.git
cd incident-dashboard
```

### 2. Create environment files

```bash
# Backend configuration
cp backend/.env.example backend/.env

# Frontend configuration  
cp frontend/.env.local.example frontend/.env.local
```

### 3. Configure environment variables

Update the `.env` files with your settings:

**backend/.env:**
```env
SERVER_PORT=8080
DATABASE_URL=postgres://postgres:postgres@localhost:5432/incident_db?sslmode=disable
QDRANT_URL=http://localhost:6333
JWT_SECRET=your-secure-random-string
GOOGLE_CLIENT_ID=your-google-client-id
GOOGLE_CLIENT_SECRET=your-google-client-secret
ENVIRONMENT=development
```

**frontend/.env.local:**
```env
NEXT_PUBLIC_API_URL=http://localhost:8080/api
GOOGLE_CLIENT_ID=your-google-client-id
GOOGLE_CLIENT_SECRET=your-google-client-secret
```

### 4. Start services with Docker Compose

```bash
docker-compose up -d
```

### 5. Access the application

- **Frontend:** http://localhost:3000
- **Backend API:** http://localhost:8080
- **API Docs:** http://localhost:8080/api/docs
- **Qdrant Dashboard:** http://localhost:6333/dashboard

## Configuration

### Environment Variables

#### Backend (backend/.env)

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_PORT` | `8080` | Backend server port |
| `DATABASE_URL` | `postgres://postgres:postgres@localhost:5432/incident_db?sslmode=disable` | PostgreSQL connection string |
| `QDRANT_URL` | `http://localhost:6333` | Qdrant vector database URL |
| `QDRANT_API_KEY` | _(empty)_ | Qdrant API key (if required) |
| `JWT_SECRET` | `change-me-in-production` | Secret for JWT token signing |
| `GOOGLE_CLIENT_ID` | _(empty)_ | Google OAuth client ID |
| `GOOGLE_CLIENT_SECRET` | _(empty)_ | Google OAuth client secret |
| `ENVIRONMENT` | `development` | `development` or `production` |

#### Frontend (frontend/.env.local)

| Variable | Default | Description |
|----------|---------|-------------|
| `NEXT_PUBLIC_API_URL` | `http://localhost:8080/api` | Backend API base URL |
| `GOOGLE_CLIENT_ID` | _(empty)_ | Google OAuth client ID |
| `GOOGLE_CLIENT_SECRET` | _(empty)_ | Google OAuth client secret |
| `NODE_ENV` | `development` | Node environment |
| `NEXT_PUBLIC_ENABLE_DEBUG_MODE` | `false` | Enable debug mode |
| `NEXT_PUBLIC_AUTH_PROVIDER` | `google` | Authentication provider |
| `NEXT_PUBLIC_DEFAULT_THEME` | `light` | Default UI theme |

### Database Migrations

Migrations are automatically applied when the backend container starts. SQL migration files are in `backend/migrations/`.

## API Documentation

Once the backend is running, visit http://localhost:8080/api/docs for the interactive Swagger UI documentation.

### Key Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/incidents` | List all incidents |
| POST | `/api/incidents` | Create new incident |
| GET | `/api/incidents/:id` | Get incident by ID |
| PUT | `/api/incidents/:id` | Update incident |
| DELETE | `/api/incidents/:id` | Delete incident |
| GET | `/api/search` | Unified search |
| GET | `/api/skills` | List skills |
| POST | `/api/skills` | Create skill |
| GET | `/api/health` | Health check |

## Project Structure

```
incident-dashboard/
├── backend/                    # Go API server
│   ├── cmd/server/            # Main entry point
│   ├── internal/
│   │   ├── handlers/         # HTTP handlers
│   │   ├── models/           # Data models
│   │   ├── repository/       # Database access
│   │   └── services/         # Business logic
│   ├── migrations/           # SQL migrations
│   └── .env.example          # Environment template
├── frontend/                  # Next.js application
│   ├── app/                  # App Router pages
│   ├── components/           # UI components
│   ├── hooks/                # Custom React hooks
│   ├── lib/                  # Utilities, API client
│   └── .env.local.example    # Environment template
├── docs/                      # Project documentation
├── docker-compose.yml         # Docker Compose configuration
└── README.md                 # This file
```

## Troubleshooting

### Services not starting

Check if ports are already in use:
```bash
# Check port usage
lsof -i :5432  # PostgreSQL
lsof -i :6333  # Qdrant
lsof -i :8080  # Backend
lsof -i :3000  # Frontend
```

### Database connection issues

1. Ensure PostgreSQL container is healthy: `docker-compose ps db`
2. Check logs: `docker-compose logs db`
3. Verify `DATABASE_URL` in backend/.env

### Qdrant vector search not working

1. Ensure Qdrant is healthy: `docker-compose ps qdrant`
2. Check logs: `docker-compose logs qdrant`
3. Verify `QDRANT_URL` matches the Qdrant service port mapping

### Frontend cannot connect to backend

1. Check backend is running: `docker-compose ps backend`
2. Verify `NEXT_PUBLIC_API_URL` points to correct backend URL
3. Check browser console for CORS errors

### Reset everything

```bash
# Stop and remove containers, volumes, networks
docker-compose down -v

# Rebuild and start fresh
docker-compose up -d --build

# Verify all services are healthy
docker-compose ps
```

### View logs

```bash
# All services
docker-compose logs -f

# Specific service
docker-compose logs -f backend
docker-compose logs -f db
```

## Development

### Local Backend Development

```bash
cd backend
go run cmd/server/main.go
```

### Local Frontend Development

```bash
cd frontend
npm install
npm run dev
```

### Running Tests

```bash
# Backend tests
cd backend && go test ./...

# Frontend tests
cd frontend && npm run test
```

## Contributing

1. Create a feature branch: `git checkout -b feature/your-feature-name`
2. Make your changes and commit: `git commit -m 'Add feature: description'`
3. Push to the branch: `git push origin feature/your-feature-name`
4. Open a Pull Request to the `develop` branch

### Code Standards

- Backend: Run `go fmt` and `go vet` before committing
- Frontend: Run `npm run lint` and ensure TypeScript compiles
- All: Write tests for new functionality

## License

Internal use only. All rights reserved.