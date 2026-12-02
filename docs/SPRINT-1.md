# Sprint 1 — Concept Management & Prerequisite Graph

## 1. Sprint Objective

Establish the core knowledge domain of Gapwise by implementing **Concept Management** and the **Prerequisite Graph**:
- Persist DSA concepts in PostgreSQL with unique slugs, names, and descriptions.
- Model prerequisite relationships as a Directed Acyclic Graph (DAG) with full cycle prevention.
- Expose RESTful APIs for concept and relationship lifecycle operations.
- Build a functional, understandable web interface in React + TypeScript to browse, view, and inspect the concept graph.

---

## 2. Scope

### In Scope
- **Concept Catalog**: CRUD operations for concepts stored in PostgreSQL.
- **Prerequisite Graph**: Directed relationships where a concept depends on one or more prerequisites.
- **DAG Invariants**: Prevention of duplicate links, self-dependencies, and cyclical prerequisites.
- **Database Layer**: Clean PostgreSQL connection pool in `api/internal/db/` using standard library `database/sql` with `pgx/v5`.
- **RESTful HTTP API**: Endpoints for concepts, graph inspection, and prerequisite association.
- **Frontend UI**: Concept list, concept detail viewer, prerequisite/dependent explorer, and DAG visualization with loading and error states.
- **Automated Tests**: Unit and integration test coverage for domain rules, cycle detection, and HTTP routes.

### Out of Scope (Deferred to Future Sprints)
- Questions and coding challenges (Sprint 2).
- Learner submission tracking and mastery estimation (Sprint 3).
- Gap detection heuristics and recommendation algorithms (Sprint 4).
- User authentication and multi-tenancy.
- Complex ORM libraries or graph databases (e.g. Neo4j).

---

## 3. Architecture Decisions

1. **Modular Monolith**:
   All components live in the single repository with clear Go package boundaries:
   - `api/internal/db/`: Database connection management, pooling, and ping checks.
   - `api/internal/concept/`: Domain types, database repository (queries), and graph validation logic.
   - `api/internal/httpapi/`: HTTP request decoding, route handling, error mapping, and CORS.
2. **Relational Graph Representation**:
   Represent the DAG using an adjacency table (`concept_prerequisites`) in PostgreSQL with composite keys `(concept_id, prerequisite_id)`.
3. **In-Code Cycle Detection**:
   Before establishing a directed edge `(P -> C)` (meaning $P$ is a prerequisite for $C$), perform a reachability traversal (BFS) across the current graph. If a path already exists from $C$ to $P$, adding $P \to C$ would close a cycle and is rejected immediately with HTTP 409 Conflict.
4. **Standard SQL Driver**:
   Use `github.com/jackc/pgx/v5/stdlib` with Go's built-in `database/sql` package to keep database interactions transparent, readable, and free of heavy ORM magic.
5. **Embedded Migrations**:
   Versioned `.sql` migrations in `api/migrations/` embedded via Go's `//go:embed` directive and applied via `api/cmd/migrate`.
6. **Port 5433 for Local Docker PostgreSQL**:
   To avoid collisions with any native PostgreSQL running on host port 5432, Gapwise consistently binds Docker PostgreSQL to host port `5433`.
7. **CORS Loopback Interchangeability for Local Development**:
   Vite is configured to bind locally to `127.0.0.1:5173`, whereas the backend defaults to `http://localhost:5173`. In web standards (RFC 6454), `http://127.0.0.1:5173` and `http://localhost:5173` are distinct origins. To enable seamless local development without relaxing security, the backend CORS middleware implements an `isAllowedOrigin(origin, allowedOrigin)` check:
   - When either `http://localhost:5173` or `http://127.0.0.1:5173` is configured (the default development setup), requests from both loopback origins are permitted.
   - Non-local and custom origins configured via `CORS_ALLOWED_ORIGIN` remain strictly enforced.
   - Arbitrary origins and wildcards (`*`) remain blocked.
   - Preflight `OPTIONS` requests are handled explicitly (returning HTTP 204 No Content for permitted origins, HTTP 403 Forbidden for disallowed origins).

---

## 4. Database Design

### Concepts Table (`concepts`)
| Column | Type | Constraints | Description |
| :--- | :--- | :--- | :--- |
| `id` | `UUID` | `PRIMARY KEY DEFAULT gen_random_uuid()` | Unique immutable identifier |
| `name` | `VARCHAR(255)` | `NOT NULL` | Human-readable concept title |
| `slug` | `VARCHAR(255)` | `NOT NULL UNIQUE` | URL-friendly unique identifier |
| `description`| `TEXT` | `NOT NULL DEFAULT ''` | Detailed explanation of the concept |
| `created_at` | `TIMESTAMPTZ` | `NOT NULL DEFAULT CURRENT_TIMESTAMP` | Row creation timestamp |
| `updated_at` | `TIMESTAMPTZ` | `NOT NULL DEFAULT CURRENT_TIMESTAMP` | Last updated timestamp |

### Prerequisites Join Table (`concept_prerequisites`)
| Column | Type | Constraints | Description |
| :--- | :--- | :--- | :--- |
| `concept_id` | `UUID` | `NOT NULL REFERENCES concepts(id) ON DELETE CASCADE` | The dependent concept |
| `prerequisite_id` | `UUID` | `NOT NULL REFERENCES concepts(id) ON DELETE CASCADE` | The required prerequisite concept |
| *Composite PK* | `(concept_id, prerequisite_id)` | `PRIMARY KEY` | Enforces uniqueness of edges |
| *Check Constraint*| `chk_no_self_prerequisite` | `CHECK (concept_id <> prerequisite_id)` | Prevents self-loops |

- **Index**: `idx_concept_prerequisites_prerequisite_id` on `prerequisite_id` for efficient reverse lookups ("which concepts depend on this prerequisite?").

---

## 5. Concept Catalog

The system includes 9 foundational DSA concepts seeded in migration `000002`:

1. **Arrays** (`arrays`): Contiguous memory data structure that stores elements of the same type with index-based access.
2. **Recursion** (`recursion`): Problem-solving method where a function calls itself to solve smaller instances of the same problem.
3. **Queues** (`queues`): Linear First-In, First-Out (FIFO) data structure supporting enqueue and dequeue operations.
4. **Binary Trees** (`binary-trees`): Hierarchical tree data structure in which each node has at most two children (left and right).
5. **Tree Traversal** (`tree-traversal`): Techniques for systematically visiting every node in a tree, such as preorder, inorder, and postorder.
6. **Graphs** (`graphs`): Non-linear data structure consisting of a set of vertices (nodes) connected by edges.
7. **Graph Representation** (`graph-representation`): Methods for storing graphs in memory, primarily adjacency lists and adjacency matrices.
8. **DFS** (`dfs`): Depth-First Search algorithm that explores as deep as possible along each branch before backtracking.
9. **BFS** (`bfs`): Breadth-First Search algorithm that explores neighbor nodes level by level across a graph or tree.

### Prerequisite Relationships
```text
Recursion ──────┐
                ▼
Binary Trees ──► Tree Traversal

Arrays ─────────┐
                ▼
Graphs ────────► Graph Representation ──► DFS
                        │
                        ▼
Queues ────────────────► BFS
```

---

## 6. Prerequisite Graph Rules

1. **Directionality**: An edge connects `prerequisite_id -> concept_id` ($P \to C$), meaning understanding $P$ is required before learning $C$.
2. **Acyclicity (DAG)**: No circular dependency chains ($A \to B \to C \to A$) are permitted.
3. **No Self-Dependencies**: A concept cannot be a prerequisite of itself ($C \to C$).
4. **No Duplicate Edges**: Exactly one edge can exist between any ordered pair $(P, C)$.
5. **Multiple Prerequisites**: A concept may require 0, 1, or many prerequisite concepts.
6. **Multiple Dependents**: A concept may be a prerequisite for 0, 1, or many dependent concepts.
7. **Forest Structure**: Disconnected components, parallel branches, and independent root concepts (e.g. Arrays, Recursion) are valid.

---

## 7. API Endpoints

| Method | Path | Status | Description |
| :--- | :--- | :--- | :--- |
| `GET` | `/health` | **Implemented** | Service liveness probe returning status and service name. |
| `GET` | `/api/concepts` | **Implemented** | List all concepts sorted by name ascending. |
| `GET` | `/api/concepts/{id}` | **Implemented** | Retrieve a single concept by UUID or slug with prerequisites and dependents. |
| `POST` | `/api/concepts` | **Implemented** | Create a new concept with name, unique slug, and description. |
| `PUT` | `/api/concepts/{id}` | **Implemented** | Update an existing concept's name, slug, or description. |
| `DELETE` | `/api/concepts/{id}` | **Implemented** | Delete a concept (prerequisite relationships are removed through database cascading). |
| `GET` | `/api/concepts/{id}/prerequisites` | **Implemented** | List all immediate prerequisite concepts for a given concept. |
| `GET` | `/api/concepts/{id}/dependents` | **Implemented** | List all immediate dependent concepts for a given concept. |
| `GET` | `/api/graph` | **Implemented** | Export the complete graph (nodes and directed edges) for visualization. |
| `POST` | `/api/concepts/{id}/prerequisites` | **Implemented** | Add a prerequisite relationship with cycle and self-dependency prevention. |
| `DELETE` | `/api/concepts/{id}/prerequisites/{prereqId}` | **Implemented** | Remove a prerequisite relationship. |

---

## 8. Frontend Implementation

1. **Concept Catalog View**:
   - Search/filter input to filter concepts by name or slug.
   - List of concepts showing name, slug, and description snippet.
   - Active selection highlighting.
2. **Concept Detail Inspector**:
   - Detailed inspection card showing name, slug, description, UUID, and timestamps.
   - Direct prerequisites list with click-to-navigate and removal button.
   - Direct dependents list with click-to-navigate.
   - "+ Add Prerequisite" dropdown form with cycle error reporting.
   - Concept deletion trigger (prerequisite relationships are removed through database cascading).
3. **Interactive Graph Visualizer (DAG)**:
   - Topological tier grouping (Tier 0 Foundations, Tier 1 Representations, Tier 2 Algorithms).
   - Directed edge summary with dynamic highlighting when nodes are selected.
4. **Create Concept Dialog**:
   - Modal form with automatic slug suggestion and validation.
5. **State Feedback**:
   - Connection status indicator in the topbar with refresh control.
   - Loading spinners, error notice banners, and empty search results.

---

## 9. Testing & Verification

- **Go Unit Tests & Package Verification**:
  - `internal/db`: `TestDefaultURL` covering explicit `DATABASE_URL` and port 5433 fallback.
  - `internal/concept`: `TestWouldCreateCycle` verifying DAG cycle prevention (self-loops, direct cycles, transitive cycles, non-cycle branching).
  - `internal/httpapi`:
    - `TestHealthReturnsServiceStatus`: Verifies health payload JSON and service name.
    - `TestHealthAllowsConfiguredFrontendOrigin`: Verifies `Access-Control-Allow-Origin` header for configured origin.
    - `TestCORSPolicy`: Verifies complete CORS behavior:
      - Localhost allowed (`GET` with `Origin: http://localhost:5173` receives CORS headers).
      - 127.0.0.1 allowed (`GET` with `Origin: http://127.0.0.1:5173` receives CORS headers).
      - Unrelated origin blocked (`OPTIONS` from `http://evil.example.com` returns 403 Forbidden).
      - Unrelated origin receives no CORS headers on normal `GET`.
      - OPTIONS preflight handled correctly (returns 204 No Content with `Access-Control-Allow-Methods` and `Access-Control-Allow-Headers` for both `127.0.0.1` and `localhost`).
    - `TestConceptsCRUD`: Create, duplicate slug rejection (409), list, get by slug/ID, update, delete.
    - `TestPrerequisitesAndCycleDetection`: Valid edges, transitive cycle rejection (409), self-edge rejection (400), graph export.
- **Frontend Verification**:
  - **Development Address**: Vite dev server binds to `http://127.0.0.1:5173` (as configured in `web/vite.config.ts`). The API server defaults to allowing `http://localhost:5173`, and the CORS middleware permits both `http://127.0.0.1:5173` and `http://localhost:5173`.
  - **Connection Verification**: Verified live connection between frontend (`http://127.0.0.1:5173`) and backend (`http://localhost:8080`), successfully loading health status and all 9 seeded concepts.
  - `npm run typecheck`: Passed with strict TypeScript and `verbatimModuleSyntax`.
  - `npm run build`: Production bundle built cleanly with Vite.

---

## 10. Sprint Tasks and Status Checklist

- [x] **Task 1: Database Migration Foundation** (Migration `000001` creating tables and constraints).
- [x] **Task 2: Host Port Alignment** (Configured port `5433` for Docker PostgreSQL to avoid host collisions).
- [x] **Task 3: Seed Initial Concepts** (Migration `000002` with 9 concepts and 7 prerequisite links).
- [x] **Task 4: Database Connection Pool Package** (`api/internal/db/` with graceful ping and pool config).
- [x] **Task 5: Concept Repository & DAG Cycle Detection** (`api/internal/concept/` with queries and BFS cycle validation).
- [x] **Task 6: HTTP Handlers & Route Registration** (`api/internal/httpapi/` for concepts, prerequisites, and graph).
- [x] **Task 7: Server Integration** (Wired database pool and concept repository into `api/cmd/server/main.go`).
- [x] **Task 8: Frontend Concept Explorer & Management UI** (`web/src/` with catalog, details, and visual DAG).
- [x] **Task 9: Local Origin CORS Compatibility & Preflight Handling** (`isAllowedOrigin` supporting both `http://localhost:5173` and `http://127.0.0.1:5173` with full `TestCORSPolicy` test suite).
- [x] **Task 10: End-to-End Verification** (All unit tests passing, frontend typecheck and production build passing, live connection verified).

---

## 11. Acceptance Criteria Status

1. **PostgreSQL schema**: `concepts` and `concept_prerequisites` tables configured with migrations `000001` and `000002`. -> **Verified**
2. **`GET /api/concepts`**: Returns JSON array of concepts. -> **Implemented & Tested**
3. **`POST /api/concepts`**: Creates a concept, rejecting duplicates or empty slugs. -> **Implemented & Tested**
4. **`POST /api/concepts/{id}/prerequisites`**: Validates relationships, returning 409 Conflict on cycles and 400 Bad Request on self-loops. -> **Implemented & Tested**
5. **`GET /api/graph`**: Returns complete node list and directed edge list. -> **Implemented & Tested**
6. **Frontend UI**: Loads and verified at `http://127.0.0.1:5173` (with `http://localhost:5173` also supported by default CORS policy), connects to backend, allows browsing concepts, inspecting relationships, navigating prerequisites, creating concepts, and exploring the visual DAG tiers. -> **Implemented & Verified**
7. **Go tests & quality checks**: `go test -v -count=1 ./...` and `go vet ./...` pass cleanly with full coverage of concepts, repository, cycle detection, and CORS policies. -> **Verified**
8. **Frontend verification**: `npm run typecheck` and `npm run build` pass cleanly; frontend-to-backend connection verified working. -> **Verified**

---

## 12. Current Progress

**Sprint 1 is feature-complete and verified.** The repository has a working, tested, and documented concept knowledge graph foundation with database persistence, cycle prevention, REST API, cross-origin compatibility for local development, and an interactive React frontend.
