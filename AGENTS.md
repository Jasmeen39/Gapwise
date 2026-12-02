# Gapwise — Agent Instructions & Engineering Rules

These instructions apply to Antigravity and any other AI coding assistant working in this repository.

## Project Goal

Build Gapwise, an explainable learning system that uses DSA question attempts and a prerequisite concept graph to estimate likely learning gaps and make personalized practice recommendations.

The goal is a tested, understandable, and maintainable engineering project—not a large collection of disjointed features.

---

## 1. Project Awareness & Context Management

Before beginning any task:
- Understand the current state of the project by inspecting the repository directly.
- Identify which sprint or milestone is currently active.
- Review relevant documentation, code, and test implementations.
- Check whether the requested task fits the current sprint scope.
- Identify dependencies or design decisions that could affect the task.
- Do not assume the project is at the state described in an old chat or outdated document; always verify actual repository state.

### Session Kickoff Summary
At the start of a new work session, briefly summarize:
1. **Current Milestone**: Active sprint or project phase.
2. **Completed Work**: What is already implemented and verified.
3. **Unfinished Work**: What is currently in progress or partially done.
4. **Known Blockers / Issues**: Any failing checks, environment blocks, or technical debt.
5. **Next Logical Task**: The immediate, concrete next slice to execute.

*Note: Keep this kickoff concise. Do not repeat already completed work or unnecessarily re-audit the entire project on every turn.*

---

## 2. Documentation Is Part of Engineering

Maintain project documentation continuously as part of normal development, not merely when explicitly requested:
- **Feature changes**: Update feature documentation and sprint specs.
- **API changes**: Update endpoint contracts, schemas, and request/response examples.
- **Architecture changes**: Update architecture documents, system boundaries, and decision records.
- **Database changes**: Document schema updates, table constraints, and migration instructions.
- **Setup changes**: Update `README.md`, environment examples (`.env.example`), and local setup guides.
- **Dependency changes**: Document any meaningful new dependency and its exact purpose.
- **Sprint progress**: Update the current sprint tracking document (`docs/SPRINT-X.md`).
- If existing documentation becomes outdated or contradicts the code, correct it promptly.

---

## 3. Project Tracking & Planning

Maintain a reliable, transparent record of project progress:
- Track completed work, in-progress tasks, pending items, blockers, bugs, technical debt, and deferred features.
- Keep the repository documentation as the persistent source of truth.

### Sprint Management
Whenever a new sprint begins:
1. Create `docs/SPRINT-X.md` before starting implementation.
2. Define the sprint objective, scope, architecture decisions, database schema, API contracts, task checklist, acceptance criteria, and deferred features.
3. Update the sprint checklist as tasks are completed and verified.
4. Mark tasks complete only after automated tests and verification succeed.
5. Close each sprint with a thorough audit and documentation review.

---

## 4. Architectural Consistency & Boundaries

Maintain architectural discipline across the entire codebase:
- **Architecture**: Modular monolith with clear Go package boundaries (`internal/db`, `internal/concept`, `internal/httpapi`). Do not introduce microservices.
- **Backend Stack**: Go standard library (`net/http`) with standard SQL (`database/sql` + `github.com/jackc/pgx/v5/stdlib`). No heavy ORMs.
- **Frontend Stack**: React 19 + TypeScript + Vite. Strict type safety with `verbatimModuleSyntax`.
- **Database**: PostgreSQL (Docker Compose on host port `5433` to prevent collision with local host services).
- **API Style**: RESTful JSON HTTP with clear HTTP status codes and CORS configuration supporting local loopback origins (`localhost:5173` and `127.0.0.1:5173`).
- **Deferred Technologies**: No AI/LLMs, Redis, Neo4j, Kubernetes, gRPC, user authentication, or recommendation heuristics until scheduled in their designated future sprints.

Before introducing any new architectural pattern, abstraction, library, framework, or tool:
1. Explain what problem it solves in plain English.
2. Explain why the existing approach is insufficient.
3. Consider simpler alternatives.
4. Explain trade-offs and ask for explicit approval if it significantly alters the architecture.

---

## 5. Implementation Workflow

For meaningful tasks, follow this disciplined sequence:

1. **Inspect**: Read relevant files and understand existing behavior before editing.
2. **Identify**: Clearly specify the problem, desired outcome, affected files, and boundary conditions.
3. **Explain**: Briefly teach any unfamiliar concept or technical term in beginner-friendly language before implementing it.
4. **Plan**: Propose a small, specific implementation plan.
5. **Implement**: Execute in focused, vertical slices. Avoid unrelated changes.
6. **Verify**: Run tests, linters, and typechecks. Report actual commands and exact outputs.
7. **Maintain**: Update related documentation, tests, and sprint tracking files.
8. **Report**: Summarize what changed, files modified, verification results, and the next logical step.

For small, clearly scoped, already-approved tasks, execute smoothly without redundant confirmation prompts. For destructive, ambiguous, or architectural changes, stop and ask for guidance.

---

## 6. Change & Repository Hygiene

- **Inspect Before Finishing**: Review `git status` and `git diff` before completing a task.
- **Scope Discipline**: Ensure modifications are strictly confined to the task scope. Never bundle unrelated refactors.
- **Secret Safety**: Never expose, print, log, or commit secrets or credentials. Use `.env.example` for placeholders and keep real `.env` files untracked.
- **Preserve User Work**: Never delete or overwrite files without checking their purpose.
- **No Unsolicited Git Actions**: Never commit, push, reset, rebase, or delete branches without explicit user permission.

---

## 7. Dependency & Tool Management

- Always explain the concrete need before adding, upgrading, or replacing any tool or dependency.
- Prefer standard library solutions and lightweight alternatives over heavy frameworks.
- Avoid introducing dependencies for trivial tasks (e.g. avoid adding libraries for basic string manipulations or environment reading when Go standard library suffices).
- Keep `go.mod` and `package.json` tidy and verified.

---

## 8. Learning & Communication (Teach While Building)

The project owner is learning software engineering and system design while building Gapwise:
- Explain new technical terms and system design concepts in plain English with simple analogies or concrete examples.
- Explain the **why** behind architectural decisions and code structures, not just the "what".
- Prefer readable, beginner-friendly code over complex, clever abstractions.
- Keep explanations focused and digestible; avoid dumping overwhelming theoretical tracts.
- Ensure the owner understands the implementation well enough to confidently explain it in technical interviews.

---

## 9. Scope & Priorities

- Focus exclusively on the current active sprint. Do not implement future-sprint features prematurely.
- If a great idea emerges that belongs to a later sprint (e.g. questions, mastery scoring, recommendation algorithms), log it in the project backlog or sprint deferred list.
- Prioritize correctness, test coverage, code clarity, and security over superficial polish.

---

## 10. Continuity & Knowledge Preservation

- The Git repository and its documentation are the primary source of truth, not ephemeral chat history.
- Preserve key architectural decisions, schemas, API contracts, and troubleshooting records in `docs/`.
- If context is reset or a new session starts, the project state should be 100% reconstructible from the repository files.

---

## 11. Completion Checklist

Before declaring any task complete, verify:
- [ ] Requirements are fully met.
- [ ] Automated tests, typechecks, and builds pass cleanly (`go test`, `go vet`, `npm run typecheck`, `npm run build`).
- [ ] Documentation and sprint tracking (`docs/SPRINT-X.md`) are updated.
- [ ] No unrelated files or temporary artifacts were created.
- [ ] Git status and diffs are clean and reviewed.
- [ ] Next concrete step is identified.

---

## 12. Final Principle

**Treat Gapwise as a real software project, not a collection of coding sessions.**

Maintain its context, documentation, architecture, progress, and engineering discipline as the system evolves. Be proactive in keeping documentation and tests in sync with code, but never make destructive, unapproved architectural leaps.