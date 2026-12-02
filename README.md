# Gapwise

An explainable learning gap detection and personalized practice recommendation engine.

Gapwise analyzes a learner's DSA practice history and concept prerequisites to identify likely learning gaps, uncover prerequisite weaknesses, and recommend what to practice next.

## Current Milestone: Sprint 1 Complete

Sprint 1 (Concept Management & Prerequisite Graph) is complete and verified. The repository currently provides:

- React 19 + TypeScript + Vite frontend for browsing concepts, managing prerequisites, and visualizing the prerequisite DAG
- Go HTTP API (`net/http` + `database/sql` + `pgx/v5`) exposing `/health`, `/api/concepts`, and `/api/graph`
- PostgreSQL 17 development database managed by Docker Compose (host port `5433`)
- Embedded SQL migrations (`api/cmd/migrate`) creating the concept/prerequisite schema and seeding 9 initial DSA concepts
- Go unit tests (`go test`, `go vet`, `gofmt`) and frontend typecheck/build in GitHub Actions

See [docs/SPRINT-1.md](docs/SPRINT-1.md) for the full Sprint 1 architecture, schema, API contracts, and verification details.

## Recommended Development Environment: Antigravity

We use Antigravity as an AI-assisted editor, not as a replacement for understanding or testing the code.

Open the existing `Gapwise` folder as the workspace; do not ask Antigravity to regenerate the project in a separate location.

The repository includes `AGENTS.md`, which gives Antigravity persistent project instructions. Antigravity discovers workspace `AGENTS.md`/`GEMINI.md` rule files automatically.

Read [docs/ANTIGRAVITY.md](docs/ANTIGRAVITY.md) for the recommended setup and the first prompt to use with the agent.

## Prerequisites

On Windows, use PowerShell and install:

- Node.js 22 or newer (npm is included)
- Go 1.23 or newer
- Docker Desktop with Docker Compose
- Git

## Run Locally (Windows / PowerShell)

Run these commands from the extracted `Gapwise` folder unless a step says otherwise.

### 1. Configure and Start PostgreSQL

Make sure Docker Desktop is running, then run:

```powershell
Copy-Item .env.example .env
docker compose up -d db
docker compose ps
```

Wait until the `db` service reports `healthy`. Docker PostgreSQL maps container port `5432` to host port `5433` by default (via `POSTGRES_PORT=5433`) to avoid collisions with any native PostgreSQL installation.

The values in `.env.example` are only for local development. Do not reuse the example password in a shared or exposed environment.

### 2. Apply Database Migrations

Open a **second terminal** at the project root and apply the embedded SQL migrations:

```powershell
Set-Location .\api
go run ./cmd/migrate up
```

This creates the `concepts` and `concept_prerequisites` tables and seeds the 9 initial DSA concepts and 7 prerequisite relationships.

> **Note:** Go's `os.Getenv` does not automatically load `.env`. If you changed credentials or `POSTGRES_PORT` in `.env`, set `DATABASE_URL` in your PowerShell session before running `migrate` or `server`. Otherwise both default to port `5433` and the `.env.example` credentials.

### 3. Start the Go API

In the same `api\` terminal (or a new one):

```powershell
go test ./...
go vet ./...
go run ./cmd/server
```

Keep this terminal open.

The API listens at `http://localhost:8080` by default.

- Open [http://localhost:8080/health](http://localhost:8080/health) — expected JSON:

```json
{"status":"ok","service":"gapwise-api"}
```

- Open [http://localhost:8080/api/concepts](http://localhost:8080/api/concepts) — returns the JSON array of seeded concepts.

### 4. Start the Frontend

Open a **third terminal** at the project root:

```powershell
Set-Location .\web
npm install
npm run dev
```

The API URL defaults to `http://localhost:8080`.

To change it, copy `web/.env.example` to `web/.env` and edit `VITE_API_BASE_URL`.

Vite binds locally to `127.0.0.1:5173` (`web/vite.config.ts`). Open [http://127.0.0.1:5173](http://127.0.0.1:5173) (or `http://localhost:5173`; the API's local CORS policy permits both loopback origins).

The backend connection indicator should report **Connected**, and the concept catalog and **Prerequisite Graph** view should load the 9 seeded concepts.

## Environment Settings

- Root `.env`: read by Docker Compose for PostgreSQL settings (`POSTGRES_DB`, `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_PORT` defaulting to `5433`).
- `DATABASE_URL`: explicit PostgreSQL connection string for `api/cmd/migrate` and `api/cmd/server` (when unset, defaults to `postgres://learning_gap_dev:change-me-local-only@localhost:5433/learning_gap_dev?sslmode=disable`, or uses `POSTGRES_*` variables if exported in the shell).
- `API_PORT`: Go API port (default `8080`); set it in the shell before starting Go if you need to override it.
- `CORS_ALLOWED_ORIGIN`: allowed frontend origin (default `http://localhost:5173`; `http://127.0.0.1:5173` is also allowed alongside it for local development).
- `web/.env`: Vite frontend settings, including `VITE_API_BASE_URL`.

PowerShell override example, run from the project root in the API terminal:

```powershell
$env:API_PORT = "8080"
$env:CORS_ALLOWED_ORIGIN = "http://localhost:5173"
$env:DATABASE_URL = "postgres://learning_gap_dev:change-me-local-only@localhost:5433/learning_gap_dev?sslmode=disable"
Set-Location .\api
go run ./cmd/server
```

## Useful Checks

From `api/`:

```powershell
gofmt -w .
go test ./...
go vet ./...
```

From `web/`:

```powershell
npm run typecheck
npm run build
```

## Repository Map

```text
.
├── .github/workflows/ci.yml  # Automated Go and frontend checks
├── AGENTS.md                 # Persistent instructions and engineering rules
├── api/
│   ├── cmd/
│   │   ├── migrate/          # Embedded database migration CLI runner
│   │   └── server/           # API entry point
│   ├── internal/
│   │   ├── concept/          # Concept domain models, repository, and BFS cycle detection
│   │   ├── db/               # PostgreSQL connection pool and URL config
│   │   └── httpapi/          # HTTP routes, CORS middleware, and tests
│   └── migrations/           # Versioned SQL schema and seed migrations
├── docs/                     # Sprint specs, development workflow, and Antigravity guide
├── web/
│   └── src/                  # React + TypeScript application and components
├── .env.example
└── compose.yaml              # Local PostgreSQL service (host port 5433)
```

## Milestone Progress

- **Sprint 0**: Complete — project scaffold, `/health` endpoint, Docker Compose, and GitHub Actions CI ([docs/SPRINT-0.md](docs/SPRINT-0.md)).
- **Sprint 1**: Complete — PostgreSQL migrations, 9 seeded DSA concepts, REST CRUD & graph endpoints, BFS cycle detection, loopback CORS support, and interactive React concept explorer & DAG visualizer ([docs/SPRINT-1.md](docs/SPRINT-1.md)).
- **Next**: Sprint 2 — Question domain model and attempt tracking.

## Development Principle

Build small vertical slices, test them, and keep the main branch working.

Do not implement future-sprint features prematurely; keep changes aligned with the active sprint specification.
