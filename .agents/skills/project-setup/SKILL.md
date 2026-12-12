---
name: project-setup
description: >-
  Set up a fresh clone or git worktree of the gobrew repository: audit required
  tools (Go 1.27+, golangci-lint v2, Docker, optional Node.js/npx and uv),
  download Go modules, verify committed agent skills against skills-lock.json,
  start PostgreSQL 17 with catalog seeds and RustFS, optionally regenerate
  catalog seeds from external sources, and verify the workspace with make check
  and make test-integration. Use when onboarding, setting up a new clone or
  worktree, troubleshooting local environment setup, or verifying dependencies.
license: MIT
compatibility: Requires git, make, Go 1.27+, Docker, and golangci-lint v2; optional Node.js (npx) for updating skills and uv for regenerating BJCP style seeds.
---

# Project Setup (`gobrew`)

Guide a developer who just cloned `gobrew` (or created a fresh git worktree)
from zero to a verified local development environment.

## Safety rules

- **Audit first, mutate second:** always run the read-only environment check
  before installing or starting anything.
- **Never install system packages silently:** if a global tool (`go`,
  `golangci-lint`, Docker, Node.js, `uv`) is missing or outdated, show the
  exact installation commands and ask for confirmation before running them.
- **Never reset a database volume without asking:** `make db-reset` and
  `make db-down` drop the local PostgreSQL and RustFS volumes.
- **Do not re-scrape external sources by default:** all `backend/seed/*_insert.sql`
  files are already committed. Only regenerate seeds when the user asks to
  refresh them.

## Workflow

### 1. Audit the environment

Run the read-only diagnostic script from the repository root:

```sh
.agents/skills/project-setup/scripts/check_env.sh
```

Present a concise summary of what is ready, what is missing or outdated, and
any port conflicts (`5432`, `9000`, `9001`).

### 2. Resolve missing prerequisites

If any required tool is missing or below the required version, guide the user
(and ask before installing anything globally):

| Tool | Requirement | Install hint (macOS / general) |
|---|---|---|
| Go | `1.27+` (`backend/go.mod`) | `brew install go` or <https://go.dev/dl/> |
| `golangci-lint` | `v2` (`backend/.golangci.yml` uses `version: "2"`) | `brew install golangci-lint` or <https://golangci-lint.run/docs/welcome/install/> |
| Docker + Compose | Running daemon (`docker compose`) | Docker Desktop / OrbStack / Colima |
| Node.js + `npx` *(optional)* | Only needed for `make skills` / updating skills | `brew install node` or <https://nodejs.org/> |
| `uv` *(optional)* | Only needed for `make seed-styles` (`backend/tools/pdftext.py`) | `brew install uv` or <https://docs.astral.sh/uv/> |

### 3. Download Go modules and verify build

```sh
(cd backend && go mod download)
make build
```

### 4. Verify agent skills

All agent skills (project-owned and third-party skills pinned in
`skills-lock.json`) are committed in `.agents/skills/` and linked into
`.claude/skills/`, so fresh clones and git worktrees already have them out of
the box.

Only if the audit reports missing or out-of-sync third-party skills, re-sync
them with:

```sh
make skills
```

In non-interactive environments where `npx` may prompt to install the `skills`
CLI package, run:

```sh
npx --yes skills install
```

Remind the user that some coding agents (such as Claude Code or Codex) may
require starting a new session if new skills were added.

### 5. Start PostgreSQL (with seeds) and RustFS

Check the Docker status and port report from Step 1:

- **Fresh start (Docker running, ports `5432`, `9000`, `9001` free):**
  ```sh
  make db-up
  ```
  PostgreSQL 17 automatically loads all 12 `backend/seed/*.sql` files in numeric order
  on an empty volume, and RustFS starts on ports `9000` (S3 API) and `9001`
  (console).
- **Port conflict (`5432`, `9000`, or `9001` already bound):**
  Warn the user and offer options:
  1. Reuse the already-running instance if it belongs to `gobrew` and has the
     current schema.
  2. Stop the conflicting container before running `make db-up`.
  3. Run integration tests against custom endpoints via `DATABASE_URL` and
     `S3_ENDPOINT`.
- **Schema/seed changed on an existing volume:**
  Because `gobrew` has no migrations and PostgreSQL only runs
  `/docker-entrypoint-initdb.d` on an empty volume, ask for confirmation before
  running:
  ```sh
  make db-reset
  ```

#### Optional: regenerate catalog seeds from external sources

Only run this if the user explicitly wants to rebuild `backend/seed/*_insert.sql` from
upstream sources:

```sh
make seed              # seed-styles, seed-fermentables, seed-hops, seed-yeasts
```

Individual targets (`make seed-styles`, `make seed-fermentables`,
`make seed-hops`, `make seed-yeasts`) cache upstream downloads in `backend/tmp/ingest`
(gitignored). For scraping fresh HTML snapshots from Brewer's Friend or
beer-analytics, follow the **Catalog ingestion** section in `backend/README.md`.

### 6. Verify the workspace

Run the standard quality gate (build, `golangci-lint` v2, `cmd/layout`, and
unit tests with `-race`):

```sh
make check
```

If PostgreSQL and RustFS are running, run the integration test suite:

```sh
make test-integration
```

Optionally offer:
- `make cover` — unit test coverage summary (`coverage.out`).
- `make vuln` — dependency vulnerability check (`govulncheck ./...`).

### 7. Final readiness summary

Report clearly:
- What passed (`make build`, `make lint`, `make test`, `make test-integration`,
  skills verified).
- Any optional items skipped (e.g., Docker not running, `uv` not installed).
- Useful daily commands (`make check`, `make fmt`, `make db-reset`, `make seed`).
