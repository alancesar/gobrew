# AGENTS.md

gobrew is a homebrewing calculator library and logbook in Go 1.27 (`backend/`,
module `gobrew`) with a Vite + React + TypeScript + Tailwind v4 app
(`frontend/`), PostgreSQL 17 catalog/logbook storage, and RustFS (S3) for
incident photos.

## Working Contract & Verification Loop

- **Contract first.** Before non-trivial edits, state `goal`, `constraints`,
  `non_goals` (what must not be touched), and `done_when`.
- **Forbidden actions.** Never delete or weaken existing tests to make checks
  pass, never edit `backend/seed/*_insert.sql` by hand, never run `rm -rf`, and
  never add dependencies without explicit approval (dual-encoded in
  `.claude/settings.json`).
- **Map, not manual.** Open only the docs in the **Documentation Map** below
  needed for the current task.
- **Memory outside chat.** For long or multi-session tasks, track `goal / tried
  / known / next / never` in local `PROGRESS.md` (gitignored).
- **Failing test first.** For bug fixes and behavior changes, write/run a test
  that fails on current code ("show the red") before fixing it.
- **Evidence, not self-report.** Never claim "done" or "should pass" without
  command output. Run `make check` (backend), `make frontend-check` (frontend),
  or `make check-all` (both), plus `make test-integration` when touching SQL,
  repositories, or object storage.
- **Three honest exits.** Report `EXPECTED` vs `SAW` on failures:
  1. **Success** — every `done_when` item has passing command evidence.
  2. **Stall** — same failure twice: stop editing, summarize contract, tried
     dead ends, and observed output, and escalate.
  3. **Budget** — hard cap of 3 repair attempts before escalating.

## Undo-Price Gates

| Undo cost | Examples | Gate |
|---|---|---|
| **One-click undo** | Docs, unit tests, isolated bug fixes | Ship on green `make check` / `make frontend-check` |
| **Cleanup undo** | Shared formulas/helpers, API contracts, repository/logbook logic, UI flows | Green `make check-all` (+ `make test-integration` if DB/S3) + independent `@reviewer` in a separate context |
| **No undo** | `backend/seed/*_schema.sql`, `make db-reset`, destructive deletes, force push | Explicit human approval before executing (enforced via `.claude/settings.json`) |

## Repository Map

| Path | Holds |
|---|---|
| `backend/pkg/` | Pure Go domain (`measure`, `recipe`, `batch`, `catalog`, `numeric`, `usecase`) |
| `backend/internal/` | HTTP handlers/presenters (`chi`), PostgreSQL repositories + `entity`, S3 `objectstore`, `layout` analyzer |
| `backend/cmd/` | HTTP API (`api`), layout checker (`layout`), catalog seed generators (`*gen`) |
| `backend/seed/` | PostgreSQL schemas (`*_schema.sql`) and generated catalog inserts (`*_insert.sql`) |
| `frontend/` | Vite + React + TypeScript + Tailwind v4 + shadcn/ui app |
| `docs/` | Detailed architecture, conventions, ADRs, harness registry, and brand assets (`brand/`; the favicon lives in `frontend/public/`) |
| `.agents/` | Canonical skills, subagents, and hooks (symlinked into `.claude/`) |

## Quick Commands

Run `make` from the repository root (full list in [`docs/architecture.md`](docs/architecture.md)):

```sh
make check-all         # backend check + frontend check
make check             # backend: go build, golangci-lint + cmd/layout, go test -race
make frontend-check    # frontend: tsc --noEmit && vite build, eslint, vitest
make test-integration  # repository & S3 tests (needs make db-up)
```

## Documentation Map

- **Architecture, package details, commands & Paper screens** → [`docs/architecture.md`](docs/architecture.md)
- **Coding conventions, Go file layout & SQL patterns** → [`docs/conventions.md`](docs/conventions.md)
- **Accepted decisions & settled formula rules (ADRs)** → [`docs/decisions.md`](docs/decisions.md)
- **Agent harness guardrails & decay check** → [`docs/agent-harness.md`](docs/agent-harness.md)
- **Brewing formulas & logbook specification** → [`backend/README.md`](backend/README.md)
- **Catalog seed data-quality notes** → [`backend/seed/NOTES.md`](backend/seed/NOTES.md)

## Always-On Invariants

- **Linters win over prose.** `golangci-lint` v2 (`depguard`, `decorder`,
  `grouper`, `funcorder`), `cmd/layout`, `tsc --noEmit`, ESLint, and tests are
  the source of truth.
- **Canonical `.agents/` layout.** Skills, subagents, and hooks live under
  `.agents/{skills,agents,hooks}` and are symlinked into `.claude/`.
- **Independent reviewer.** `@reviewer` (`.agents/agents/reviewer.md`,
  read-only, `model: inherit`) reviews Cleanup-undo diffs against contracts,
  callers, test integrity, and `docs/decisions.md`.
- **Facts only in repo.** Pending work lives in GitHub issues; UI wireframes
  live in Paper (`docs/architecture.md`).
- **Commits & language.** Code, comments, and docs in English; Conventional
  Commits (`feat:`, `fix:`, `docs:`, `refactor:`, `chore:`, `test:`).
