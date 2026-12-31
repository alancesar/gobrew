# Conventions

## Domain & Formulas

- **Book as source of truth:** Daniels, *Designing Great Beers*. Where it is
  silent, follow the settled rules in [`docs/decisions.md`](decisions.md)
  (ADR-01) and [`backend/README.md`](../backend/README.md).
- **Doc comments are concise:** state the formula and its inputs, naming the
  author when it identifies the method (Tinseth, Rager, Garetz, Morey, Hall).
  No source citations (books, chapters, tables, articles) in code comments —
  those belong in `backend/README.md`.
- **Unrounded returns:** formulas return unrounded values; rounding happens on
  presentation.
- **Book units:** internal formula conventions follow avoirdupois ounces and US
  gallons where Daniels defines them.
- **Tests:** cover the book's worked examples and the reference cases in
  `backend/README.md`.

## Go File Layout

Every Go source file follows this declaration order:

1. One `const (...)` block, with a blank line between groups of unrelated
   constants.
2. One `var (...)` block: sentinel errors, maps, and other initializations.
3. One `type (...)` block: exported types first, then unexported, each in order
   of appearance.
4. Constructors: `New` (or `New<Suffix>`) for the type named after the package;
   `New<Type>` (or `New<Type><Suffix>`) for all other types.
5. Methods: exported, then unexported.
6. Functions: exported, then unexported.

### Database Entities

Structs with a field tagged `db` or `gorm` are declared in package `entity`
(`backend/internal/repository/postgres/entity`), each in its own file named
after the struct in `snake_case` (e.g., `BatchEvent` in `batch_event.go`),
together with its constructors and methods (test files are exempt). Keep entity
conversions pure: database lookups belong in the repository.

### Automated Enforcement

`decorder`, `grouper`, and `funcorder` in `backend/.golangci.yml`, together
with the custom `cmd/layout` analyzer, enforce all file-layout and entity rules
except blank lines between constant groups. Package import boundaries are
enforced by `depguard` in `backend/.golangci.yml`.

## SQL in Repositories

- A query shared by several methods is declared as a constant, and each method
  appends its own clause (`selectProfile + " WHERE id = $1"` in `Get`,
  `+ " ORDER BY id"` in `List`), so every caller scans the same columns into
  the same row struct.
- A query used by a single method (`INSERT`, `UPDATE`, `DELETE`) stays inline
  in that method, next to the struct whose named parameters it binds.

## Frontend

- Use `@/lib/utils` for `cn`. Never import from the npm package `cn` (blocked
  mechanically by ESLint `no-restricted-imports` in `frontend/eslint.config.js`).
- Keep TypeScript `strict: true` clean (`tsc --noEmit`), ESLint clean, and
  Vitest passing via `make frontend-check`.

## Language & Commits

- Code, comments, and documentation are in English.
- Commits follow Conventional Commits (`feat:`, `fix:`, `docs:`, `refactor:`,
  `chore:`, `test:`).
