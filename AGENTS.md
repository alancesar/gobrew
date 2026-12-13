# AGENTS.md

gobrew is a homebrewing calculator library in Go (module `gobrew`, Go 1.27),
in `backend/`, with its app in `frontend/`:
immutable measurement types with unit conversions, and brewing formulas
(IBU, gravity, color, alcohol, priming). It also ships the PostgreSQL seed for
the ingredient and style catalogs, the schema for recipes, batches and
their logbooks, and use cases that read the catalogs and store recipes,
equipment profiles, batches and logbooks there, with the photos of the
incidents in an S3-compatible storage (RustFS). The HTTP API
(`backend/cmd/api`) is delivered in waves. The app (`frontend/`) is built one wave per
Paper screen.

## Commands

Run `make` from the repository root. The Go targets run in `backend/`
(`make seed*` paths and `INGEST_DIR` are relative to it); the app ones are
`frontend-*`.

```sh
make skills  # npx skills install: sync third-party agent skills with skills-lock.json
make build   # go build ./...
make test    # go test -race ./...
make cover   # go test -race -coverprofile=coverage.out ./...
make lint    # golangci-lint run ./... (v2, .golangci.yml), then cmd/layout
make fmt     # golangci-lint fmt ./...
make check   # build, lint and test
make vuln    # govulncheck ./...
make db-up   # docker compose up: PostgreSQL loaded with seed/ (empty volume only) and RustFS
make db-reset          # db-down + db-up
make test-integration  # repository and storage tests against them, via DATABASE_URL and S3_*
make frontend-install  # npm install in frontend/
make frontend-dev      # Vite dev server on :5173, proxying /api to :8080 (API_URL)
make frontend-check    # frontend: build (tsc), lint and test (vitest)
make db-down # docker compose down -v
make seed    # regenerate seed/*_insert.sql (seed-styles, seed-fermentables, seed-hops, seed-yeasts)
```

All agent skills — project-owned (such as `project-setup`) and third-party
skills pinned in `skills-lock.json` — are committed in `.agents/skills/` and
linked into `.claude/skills/`, so they work out of the box across clones and
git worktrees in Antigravity, Claude Code and Codex. To add or update a
third-party skill, run `npx skills add` or `npx skills update` (or `make skills`
to re-sync from `skills-lock.json`) and commit `skills-lock.json`,
`.agents/skills/` and `.claude/skills/`.

`make test` skips the repository tests when `DATABASE_URL` is unset, and
the storage tests when `S3_ENDPOINT` is unset. They only add rows and
objects and look up their own, so they run in parallel on a shared
database and bucket.

## Layout

Go paths are relative to `backend/` (the Go module root), except `frontend/`,
which sits beside it.

- `pkg/measure/...`: measurement types (color, density, length, mass,
  pressure, temperature, volume), unit conversions and unit systems
  (`system`: metric or US display units).
- `pkg/recipe`: the `Recipe` (named fermentables, hops, misc ingredients
  (`Misc`: type, use, amount in g, ml or items, time; no catalog, no part
  in the stats) and yeast, a copy of
  the equipment profile, the style) and `Recipe.Stats`, which feeds it to
  the subpackages. The subpackages hold only calculation data; names live
  here.
- `pkg/recipe/...`: brewing formulas: `alcohol`, `carbonation` (priming),
  `equipment` (profile), `fermentable` (gravity, efficiency, color),
  `fermentation` (gravity projection), `hop` (IBU, BU:GU), `style` (BJCP
  range check), `yeast`.
- `pkg/batch`: the `Batch`, one brew of a recipe. It refers to the recipe
  (the plan: ingredients and estimates) and records what happened: a number
  per recipe and the planned, brew, packaging and completion dates. Its
  status and day Dn are derived from the dates (`Batch.Status`, `Batch.Day`),
  never stored; dates are days at midnight UTC (`batch.Date`). Its pre-brew
  checklist (`Batch.Checklist`) is derived from the recipe and the marks the
  batch stores (ingredients bought, starter ready, estimated cost in cents).
  Its logbook (`batch.Log`) records the brew-day steps (`StepLog`), the boil
  hops and misc added (`HopAddition`, `MiscAddition`, by index in the
  recipe; `BrewReport.Boil` lists both) and the measurements
  (`Measurement`: stage, time, any of volume, temperature, pH and gravity,
  and an optional `Point` such as pre-boil or OG; a gravity in Brix is a
  refractometer reading) and the events (`Event`: pitch with the yeast
  details, krausen, dry hop by index in the recipe, diacetyl rest, cold
  crash; planned as days Dn, done as start and end times), the optional
  maturation step (`Maturation`: vessel/racking — primary, secondary or wood
  barrel — barrel details, start date, target days, temperature, explicit
  completion date and notes, at most one per batch) and its additions
  (`MaturationAddition`: fruit, coffee, vanilla, oak, linked to a
  `recipe.SecondaryMisc` or ad hoc, with `AddedAt`, optional `RemovedAt` and
  notes) and the
  incidents (`Incident`: stage, time, title, description, severity, and
  its `Photo`s, each an object key and an image type in
  `batch.PhotoTypes`), the carbonation step (`Carbonation`: forced
  carbonation in a keg or bottle priming, at most one per batch), the
  packaging step (`Packaging`: keg volume, bottle count and size, optional
  losses and batch label, at most one per batch; the packaging date lives on
  `Batch.PackagedOn`), the conditioning step (`Conditioning`: optional
  target days, temperature, explicit completion date and notes, at most one per
  batch; conditioning starts on `Batch.PackagedOn`) and the tasting evaluation
  (`Tasting`: optional tasting date, scores in `[0, 5]` for appearance, aroma,
  flavor, body and carbonation, optional overall score override, impressions
  and next-time notes, at most one per batch). `batch.NewReport` derives everything compared
  with the recipe (planned vs. actual, efficiency so far, steps done; the
  fermentation readings corrected, attenuation and ABV so far, temperature
  against the yeast's range or the target of an event in progress, the
  projection with `fermentation.Fit`, the events' status and days, the
  incidents' days, the end of fermentation (`Stability`: the latest
  reading against the most recent one at least two days before, within
  half a point), the final gravity (the final point, corrected), the optional
  maturation (`MaturationReport`: active flag, status — done on `EndedOn` or
  `Batch.PackagedOn`, timeline days/progress, resolved additions with contact
  days, maturation-stage corrected gravity readings, pH readings for sour beers
  and temperature against target ±1 °C), the
  carbonation (`CarbonationReport`: dissolved CO₂ volumes for forced
  carbonation, or residual CO₂ and priming sugar mass for priming, with
  fallbacks for omitted elevation, highest fermentation temperature and
  volume, checked against `style.Style.Carbonation`), the packaging
  (`PackagingReport`: date and day Dn from `Batch.PackagedOn`, bottle and
  total packaged volumes, and losses falling back to the fermenter
  measurement minus the packaged volume), the conditioning
  (`ConditioningReport`: status, start/ready/end dates and days Dn, effective
  duration and temperature falling back to `Carbonation`, elapsed and remaining
  days, and progress in `[0, 1]`), the final batch result (`ResultReport`:
  planned vs. actual OG, FG, ABV, ABW and apparent attenuation from the
  original gravity — measured, else planned — and the recorded final-gravity
  point) and the tasting evaluation (`TastingReport`: effective tasting date
  falling back to `Batch.CompletedOn`, day Dn, days after packaging and overall
  score falling back to the unrounded mean of scored criteria)); none
  of it is stored.
- `pkg/catalog`: the read-only catalog entries (`Style`, the BJCP sheet
  around a `style.Style`; `Hop`; `Fermentable`; `Yeast`, with its
  product code, alternative names, alcohol tolerance and `yeast` ranges,
  nil when unknown;
  `Glassware`) and the filters
  their lists take.
- `pkg/numeric`: float formatting, rounding and comparison helpers.
- `frontend/` (repository root): the app, Vite + React + TypeScript + Tailwind v4. `src/api` (typed
  fetch of the JSON in `internal/presenter`), `src/lib` (pt-BR formatting,
  units in `localStorage`, queries with TanStack Query, grouping of batches
  under recipes), `src/components` (`ui/` is shadcn, radix base, configured in
  `components.json`; `cn` is in `src/lib/utils.ts`; `ferment/` is the
  fermentation tab, `package/` the packaging and tasting tab, `catalog/` the
  glassware and catalog pages, `calculators/` the calculators page), `src/pages`. Tokens of the Paper file are the shadcn
  variables and Tailwind `@theme` in `src/styles.css`. `npx shadcn add` also
  installs a wrong `cn` npm package and imports it: rewrite those imports to
  `@/lib/utils` and `npm uninstall cn`.
- `internal/layout`, `cmd/layout`: the analyzer for the parts of the
  file layout (see Conventions) that golangci-lint does not check.
- `pkg/usecase`: `Equipment`, `Recipe` and `Batch` use cases (Create and
  Update validate and store, Get, List, Delete; `Batch.ListByRecipe`,
  `Recipe.ListVersions`), the repository interfaces, `ErrNotFound` and
  `ErrInUse`. A recipe with batches is not changed or deleted: `Update`
  stores it as its next version (`Recipe.Version`, `Recipe.Origin`), and
  `List` shows the latest version of each recipe that matches a
  `recipe.Filter` (search by the name of the recipe, its style or BJCP code,
  or an ingredient; the style's slug). `Logbook` saves and
  deletes the steps, hop and misc additions, measurements, events, maturation
  and its additions, incidents,
  carbonation, packaging, conditioning and tasting of a
  batch, and `Logbook.Report` builds its report with the recipe version it
  brews. Photos go through `PhotoStorage`: the app never sends the file to
  the backend. `Logbook.RequestPhotoUpload` returns a key
  (`batches/{batch}/incidents/{incident}/{random}{ext}`) and a presigned
  PUT (`PresignedRequest`, with the `Content-Type` header to send);
  `AddPhoto` then checks the object is there with an accepted type and
  stores it; `PhotoURLs` signs a GET per photo. Deleting a photo, an
  incident (`DeleteIncident`) or a batch (`Batch.Delete`, by key prefix)
  deletes the rows first, then the objects.
  `Catalog` only reads:
  `List*` with a filter (search by name, trimmed; hops also by alternative
  name, yeasts by alternative name and product code) and `Get*` by slug for styles, hops, fermentables and yeasts,
  `ListGlassware` and `DefaultGlassware`
  (the glass of a recipe without a style).
- `internal/handler/logbook`: the logbook endpoints of a batch (log, report,
  steps, boil additions, measurements, fermentation events, maturation and its
  additions, incidents and their photos: presigned upload, confirmation,
  deletion and read URLs, and the carbonation, packaging, conditioning and
  tasting steps), registered on `/api/batches/{batchID}` with
  `batch.WithSubroutes`; `internal/presenter` holds the JSON models.
- `internal/handler/calculator`: the stateless calculators (alcohol,
  refractometer, forced carbonation, priming, IBU, color, efficiency), mounted
  at `/api/calculators`; no use case, only the formulas of `pkg/`. Request
  ranges and enums are `validate` tags (go-playground/validator) checked by
  `handler.Validate`, which wraps `ErrInvalidBody`; only rules across fields
  or units stay in code.
- `internal/repository/postgres`: the repositories, with sqlx on the pgx
  `database/sql` driver; schema-shaped database entities live in
  `internal/repository/postgres/entity` (one file per entity in `snake_case`).
  Values are stored in liters, grams, °C, bar and °L;
  zero optional values (post-boil volume, yeast amount, starter, maltster,
  country) are NULL. A recipe refers to its style by `style.Style.Slug` and
  reads the style's ranges back; fermentables, hops and the yeast refer to
  their catalog entry by `Slug` (empty for a custom one); `Recipe.Equipment.ID` is the profile it was
  copied from. A batch's number is the next of its recipe, computed in its
  `INSERT`; zero dates are NULL. `LogbookRepository` stores the log in
  `batch_step`, `batch_hop_addition`, `batch_misc_addition`, `batch_measurement`,
  `batch_event`, `batch_maturation`, `batch_maturation_addition`,
  `batch_incident`, `batch_incident_photo`,
  `batch_carbonation`, `batch_packaging`, `batch_conditioning` and
  `batch_tasting`, deleted with
  the batch; a measurement value not measured is NULL (0 °C is a value). Each recipe version is its own `recipe`
  row: `origin_id` is NULL in version 1 and read back as
  `COALESCE(origin_id, id)`. `CatalogRepository` reads the seeded catalogs;
  lists inside an entry (tags, purposes, flavors, substitutes, pairings)
  are `ARRAY(...)` subqueries scanned by `textArray`, and the
  alternative names of a hop or yeast a `TEXT[]` column searched with
  `unnest`; a style without a recommended glass
  (`glassware_id` NULL) reads the default one (`glassware.is_default`, the
  Shaker); and searches are `ILIKE` patterns from
  `likePattern`, which escapes the wildcards.
- `internal/objectstore`: `Store`, the `usecase.PhotoStorage` on an
  S3-compatible bucket, with aws-sdk-go-v2 (path-style, static
  credentials, checksums only when required). `Open` creates the bucket
  when missing; the presigned requests point to `Config.Endpoint`, so the
  app must reach it.
- `docker-compose.yml`: PostgreSQL 17; the `seed/` files are mounted in
  `/docker-entrypoint-initdb.d` with numeric prefixes that set their order.
  RustFS (`storage`, S3 API on 9000, console on 9001, keys `gobrew` /
  `gobrew-secret`) keeps the photos.
- `seed/`: `*_schema.sql` and `*_insert.sql` for styles, hops, fermentables,
  yeasts and glassware; `equipment_schema.sql`, `recipe_schema.sql` and
  `batch_schema.sql` and `logbook_schema.sql` (no data). `fermentable_insert.sql`
  is generated by `cmd/fermentablegen` from Brewer's Friend:
  `fermentable_pages.csv` (extracted from the fermentables table HTML by
  `fermentablegen extract`);
  `style_insert.sql` is generated by `cmd/stylegen` from the BJCP 2021
  guidelines and `style_overrides.csv`, `yeast_insert.sql` by
  `cmd/yeastgen` from beer-analytics only: `yeast_pages.csv` (extracted
  from the site's yeast pages and yeast list by `yeastgen extract`), and
  `hop_insert.sql` by
  `cmd/hopgen` from beer-analytics only: `hop_pages.csv` (extracted from
  the site's hop pages by `hopgen extract`), with the countries of
  `hops.csv` and the flavor categories of `flavors.csv` (do not edit any
  of them by hand).

## Formulas: decided rules

[backend/README.md](backend/README.md) ("Formula reference", "Gravity", "Color") is the
current statement of every formula. These rules are settled; do not reopen
them unless the user asks:

- **Boil gravity (GB)** is the gravity in the kettle at the end of the boil
  (`WortGravity`), used as is. For a full boil it equals the OG; for a
  concentrated boil topped up it is higher. Pre-boil volume and gravity play
  no part in any formula.
- **Final volume** `V_b = max(end-of-boil volume, batch size)`: water added
  after the boil dilutes; wort lost after the boil does not concentrate.
  Used by every IBU method and by the OG.
- **Gravity adjustment** `GA = max(0, (GB − 1.050) / 0.2)`, used by Rager,
  Daniels and Garetz.
- **Tinseth** uses GB too (not the average or start-of-boil gravity) and has
  no pellet factor.
- **Rager and Garetz** use continuous tanh fits of their utilization tables
  (Rager with the constant 7462), not the stair-step tables.
- **Daniels**: table 9.3 by hop form; the hop concentration factor is
  optional (`HopConcentration`), fed by the total IBU of the boil additions.
- **Garetz**: gravity, hopping rate and elevation factors only.
- **Constants**: 7489 for ounces and gallons, 1000 for grams and liters.
- **Efficiency** is brewhouse efficiency into the kettle; OG = points ÷
  `V_b`.
- **Color**: MCU (Daniels, chapter 7) with malt ratings in °L or SRM,
  converted with Morey; SRM × 1.97 = EBC.

## Reference documents

- [backend/README.md](backend/README.md): the formulas as they are now. Keep it consolidated:
  state rules and their sources, not how they were reached.
- [backend/TODO.md](backend/TODO.md): the decision log behind the formulas (sources checked,
  alternatives rejected, items still open). Read it only to revisit a
  decision or work on an open item; record new decisions there.
- [backend/seed/TODO.md](backend/seed/TODO.md): data-quality issues in the catalog sources
  and what was applied in the generated SQL.
- Bear notes "IBU Formulas" and "Fórmulas Simplificadas": the user's
  reference notes, kept in line with the README. Read them with
  `/Applications/Bear.app/Contents/MacOS/bearcli cat --title "<title>"`.

## Design (Paper)

The "gobrew — Diário de bordo" wireframes live in Paper:
<https://app.paper.design/file/01M8Z4R81221QDTR8210TX3F4V/p-1-0>.
The screens are: desktop 01 Receitas, 02 Dashboard da receita, 03 Brassagem
(D0), 04 Fermentação & maturação, 05 Envase & degustação, 09 Copos por estilo;
mobile 06 Receitas, 07 Dashboard, 08 Brassagem rápida ("Nova medição"). Use the
Paper MCP tools to read them when a feature depends on a screen.

Pending work is tracked in GitHub issues, not in files: the repository keeps
only documentation of facts.

## Conventions

- **The book is the source of truth** for formulas: Daniels, *Designing
  Great Beers*. Where it is silent, follow the rules above.
- **Doc comments are concise:** state the formula and its inputs, naming the
  author when it identifies the method (Tinseth, Rager, Garetz, Morey,
  Hall). No source citations (books, chapters, tables, articles, TODO.md):
  those belong in the README.
- Formulas return unrounded values; rounding happens on presentation.
- Units follow the book: avoirdupois ounces and US gallons.
- Tests cover the book's worked examples and the reference cases in the
  README.
- **File layout**, in this order:
  1. one `const (...)`, with a blank line between groups of unrelated
     constants;
  2. one `var (...)`: sentinel errors, maps and other initializations;
  3. one `type (...)`: exported types first, then unexported, each in the
     order they appear;
  4. constructors: `New` (or `New<Suffix>`) for the type named after the
     package, `New<Type>` for the others;
  5. methods, exported then unexported;
  6. functions, exported then unexported.

  Entities, structs with a field tagged `db` or `gorm`, are declared in
  package `entity`, each in a file of its own named after it in `snake_case`
  (e.g., `BatchEvent` in `batch_event.go`), together with its constructors
  and methods (test files are exempt). Keep those conversions pure: database
  lookups belong in the repository.

  `decorder`, `grouper` and `funcorder` (golangci-lint) and `layout`
  check all of it but the blank lines between constant groups.
- **SQL in repositories:** a query shared by several methods is a
  constant, and each method appends its own clause (`selectProfile +
  " WHERE id = $1"` in `Get`, `+ " ORDER BY id"` in `List`), so they read
  the same columns into the same row struct. A query used by one method
  (`INSERT`, `UPDATE`, `DELETE`) stays inline in it, next to the struct
  whose named parameters it binds.
- Code, comments and docs are in English. Commits follow Conventional
  Commits (`feat:`, `fix:`, `docs:`, `chore:`, `test:`).
