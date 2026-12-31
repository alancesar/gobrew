# Agent Harness Registry & Maintenance

Why each automated guardrail in this repository exists, and how to prevent
harness rot when models change.

---

## Guardrail Registry

Every important rule is written twice: once as short guidance (`AGENTS.md` or a
linked doc) and once as a deterministic check or permission wall that cannot be
skimmed past.

| Guardrail | Layer | Where | Failure class prevented |
|---|---|---|---|
| `golangci-lint` v2 + `cmd/layout` | Harness / Loop | `backend/.golangci.yml`, `backend/cmd/layout`, `.github/workflows/ci.yml` | Style drift, unchecked errors, declaration/entity layout violations, non-idiomatic Go |
| `depguard` Go import boundaries | Harness / Loop | `backend/.golangci.yml`, `.github/workflows/ci.yml` | Pure `pkg/*` importing `internal/*` or infra drivers; handlers bypassing `pkg/usecase`; `entity` doing DB lookups |
| TypeScript `strict` + ESLint `no-restricted-imports` | Harness / Loop | `frontend/tsconfig.json`, `frontend/eslint.config.js`, `.github/workflows/ci.yml` | Type errors, wrong `cn` npm package import from `npx shadcn add`, `src/api` importing UI layers |
| Unified check + race detector (`make check-all`, `make check`, `make frontend-check`) | Loop | `Makefile`, `.github/workflows/ci.yml` | Data races (`-race`), type regressions, partial or self-reported verification |
| `.claude/settings.json` `permissions.deny` | Harness (Wall) | `.claude/settings.json` | Reading/editing `.env*`, hand-editing generated `backend/seed/*_insert.sql`, `rm -rf`, force-push |
| `.claude/settings.json` `permissions.ask` | Harness / Graph (No-undo gate) | `.claude/settings.json` | Unapproved edits to `backend/seed/*_schema.sql`, `backend/go.mod`, or `frontend/package.json`; volume resets (`db-reset`/`db-down`); `git reset --hard`; direct `psql` |
| `reviewer` subagent (`model: inherit`, no `Edit`/`Write`) | Graph (L2 Judge) | `.agents/agents/reviewer.md` (symlinked in `.claude/agents/reviewer.md`) | Same-context self-review blind spots, missed caller regressions, ADR reversals, and test weakening on Cleanup-undo diffs |
| Curated `.agents/skills/` (pruned against manifests) | Harness (Context hygiene) | `.agents/skills/` (symlinked in `.claude/skills/`), `skills-lock.json` | Unused library skills (`wire/dig/fx`, `grpc/graphql`, `cobra/viper`, `testify`, unused `samber/*`) bloating context and steering agents toward unapproved dependencies |
| `docs/decisions.md` + local `PROGRESS.md` | Harness (Memory) | `docs/decisions.md`, `.gitignore`, `AGENTS.md` | Re-litigating settled brewing formulas/ADRs or losing dead ends across sessions |

---

## Filing Lessons in the Right Layer

When an agent repeats the same class of mistake, fix the owning layer instead of
adding capitalized prompt warnings:

- **Couldn't see or safely run something** → fix the **harness** (tool, doc map,
  permission wall, or `PROGRESS.md`).
- **Claimed "done" without proof or spun on the same error** → fix the **loop**
  (failing test first, unified check, boundary linter, stall exit).
- **Self-graded a high-impact change** → fix the **graph** (independent
  read-only reviewer or undo-price gate).

---

## Decay Check (On Major Model Upgrades)

1. For each rule, hook, skill, or subagent above, ask which failure class it was
   added for and whether its dependency/tool is still used.
2. Temporarily disable questionable prose rules or hooks on a scratch branch and
   run representative tasks.
3. If quality is the same or better, delete it; if worse, keep it and update the
   rationale above. Keep cheap deterministic safety checks (`permissions.deny`,
   boundary linters, `-race`/typechecks) permanent.
