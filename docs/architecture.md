# Architecture & Repository Layout

gobrew is a homebrewing calculator library and brewing logbook in Go (module
`gobrew`, Go 1.27) in `backend/`, with a React app in `frontend/`: immutable
measurement types with unit conversions, brewing formulas (IBU, gravity, color,
alcohol, priming), PostgreSQL seeds for ingredient and BJCP style catalogs,
schemas and use cases for recipes, equipment profiles, batches, and logbooks,
and S3-compatible incident photo storage (RustFS). The HTTP API
(`backend/cmd/api`) is delivered in waves; the app (`frontend/`) is built one
wave per Paper screen.

## Commands

Run `make` from the repository root. Go targets run in `backend/` (`make seed*`
paths and `INGEST_DIR` are relative to it); frontend targets use `frontend-*`.

```sh
make check-all         # backend check + frontend check
make check             # backend: build, lint and test
make frontend-check    # frontend: build (tsc), lint and test (vitest)
make build             # go build ./...
make test              # go test -race ./...
make cover             # go test -race -coverprofile=coverage.out ./...
make lint              # golangci-lint run ./... (v2, .golangci.yml), then cmd/layout
make fmt               # golangci-lint fmt ./...
make vuln              # govulncheck ./...
make api               # run HTTP API on :8080
make db-up             # docker compose up: PostgreSQL loaded with seed/ (empty volume only) and RustFS
make db-down           # docker compose down -v
make db-reset          # db-down + db-up
make test-integration  # repository and storage tests via DATABASE_URL and S3_*
make frontend-install  # npm install in frontend/
make frontend-dev      # Vite dev server on :5173, proxying /api to :8080 (API_URL)
make seed              # regenerate seed/*_insert.sql (seed-styles, seed-fermentables, seed-hops, seed-yeasts)
make skills            # npx skills install: sync third-party agent skills with skills-lock.json
```

`make test` skips repository tests when `DATABASE_URL` is unset, and storage
tests when `S3_ENDPOINT` is unset. Integration tests only add rows and objects
and look up their own, so they run in parallel on a shared database and bucket.

## Backend Layout (`backend/`)

Go paths below are relative to `backend/` (the Go module root):

- `pkg/numeric`: float formatting, rounding and comparison helpers (stdlib only).
- `pkg/measure/...`: measurement types (`color`, `density`, `length`, `mass`,
  `pressure`, `temperature`, `volume`), unit conversions and unit systems
  (`system`: metric or US display units).
- `pkg/recipe`: the `Recipe` (named fermentables, hops, misc ingredients
  (`Misc`: type, use, amount in g, ml or items, time; no catalog, no part in
  the stats) and yeast, a copy of the equipment profile, the style) and
  `Recipe.Stats`, which feeds it to the subpackages. Subpackages hold only
  calculation data; names live here.
- `pkg/recipe/...`: brewing formulas — `alcohol`, `carbonation` (priming),
  `equipment` (profile), `fermentable` (gravity, efficiency, color),
  `fermentation` (gravity projection), `hop` (IBU, BU:GU), `style` (BJCP range
  check), `yeast`.
- `pkg/catalog`: read-only catalog entries (`Style`, the BJCP sheet around a
  `style.Style`; `Hop`; `Fermentable`; `Yeast`, with its product code,
  alternative names, alcohol tolerance and `yeast` ranges, nil when unknown;
  `Glassware`) and list filters.
- `pkg/batch`: the `Batch`, one brew of a recipe. Refers to the recipe (the
  plan: ingredients and estimates) and records what happened: a number per
  recipe and the planned, brew, packaging and completion dates. Its status and
  day `Dn` are derived from the dates (`Batch.Status`, `Batch.Day`), never
  stored; dates are days at midnight UTC (`batch.Date`). Its pre-brew checklist
  (`Batch.Checklist`) is derived from the recipe and the marks stored on the
  batch (ingredients bought, starter ready, estimated cost in cents).
  - Logbook (`batch.Log`) records brew-day steps (`StepLog`), boil hops and
    misc added (`HopAddition`, `MiscAddition`, by index in the recipe;
    `BrewReport.Boil` lists both), measurements (`Measurement`: stage, time,
    any of volume, temperature, pH and gravity, and optional `Point` such as
    pre-boil or OG; a gravity in Brix is a refractometer reading), events
    (`Event`: pitch with yeast details, krausen, dry hop by index in the
    recipe, diacetyl rest, cold crash; planned as days `Dn`, done as start and
    end times), optional maturation (`Maturation`: vessel/racking — primary,
    secondary or wood barrel — barrel details, start date, target days,
    temperature, explicit completion date and notes, at most one per batch) and
    its additions (`MaturationAddition`: fruit, coffee, vanilla, oak, linked to
    a `recipe.SecondaryMisc` or ad hoc, with `AddedAt`, optional `RemovedAt`
    and notes), incidents (`Incident`: stage, time, title, description,
    severity, and `Photo`s, each an object key and image type in
    `batch.PhotoTypes`), carbonation (`Carbonation`: forced carbonation in a
    keg or bottle priming, at most one per batch), packaging (`Packaging`: keg
    volume, bottle count and size, optional losses and batch label, at most one
    per batch; the packaging date lives on `Batch.PackagedOn`), conditioning
    (`Conditioning`: optional target days, temperature, explicit completion
    date and notes, at most one per batch; starts on `Batch.PackagedOn`), and
    tasting evaluation (`Tasting`: optional tasting date, scores in `[0, 5]`
    for appearance, aroma, flavor, body and carbonation, optional overall score
    override, impressions and next-time notes, at most one per batch).
  - `batch.NewReport` derives everything compared with the recipe (planned vs.
    actual, efficiency so far, steps done; corrected fermentation readings,
    attenuation and ABV so far, temperature against the yeast's range or the
    target of an event in progress, projection with `fermentation.Fit`, events'
    status and days, incidents' days, end of fermentation `Stability`: latest
    reading against the most recent one at least two days before within half a
    point, final gravity corrected; `MaturationReport`: active flag, status —
    done on `EndedOn` or `Batch.PackagedOn`, timeline days/progress, resolved
    additions with contact days, maturation-stage corrected gravity readings,
    pH readings for sour beers and temperature against target ±1 °C;
    `CarbonationReport`: dissolved CO₂ volumes for forced carbonation, or
    residual CO₂ and priming sugar mass for priming, with fallbacks for omitted
    elevation, highest fermentation temperature and volume, checked against
    `style.Style.Carbonation`; `PackagingReport`: date and day `Dn` from
    `Batch.PackagedOn`, bottle and total packaged volumes, losses falling back
    to fermenter measurement minus packaged volume; `ConditioningReport`:
    status, start/ready/end dates and days `Dn`, effective duration and
    temperature falling back to `Carbonation`, elapsed and remaining days, and
    progress in `[0, 1]`; `ResultReport`: planned vs. actual OG, FG, ABV, ABW
    and apparent attenuation from OG — measured, else planned — and recorded FG
    point; `TastingReport`: effective tasting date falling back to
    `Batch.CompletedOn`, day `Dn`, days after packaging and overall score
    falling back to the unrounded mean of scored criteria); none of it is
    stored.
- `pkg/usecase`: `Equipment`, `Recipe`, `Batch`, `Logbook`, and `Catalog` use
  cases, repository interfaces, `ErrNotFound` and `ErrInUse`.
  - A recipe with batches is not mutated or deleted: `Update` stores it as its
    next version (`Recipe.Version`, `Recipe.Origin`), and `List` shows the
    latest version matching a `recipe.Filter` (search by recipe name, style or
    BJCP code, or ingredient; style slug).
  - `Logbook` saves/deletes steps, hop and misc additions, measurements,
    events, maturation and its additions, incidents, carbonation, packaging,
    conditioning, and tasting, and `Logbook.Report` builds its report with the
    recipe version it brews.
  - Photos go through `PhotoStorage` (app never sends file bytes to backend):
    `RequestPhotoUpload` returns key
    `batches/{batch}/incidents/{incident}/{random}{ext}` and a presigned PUT
    (`PresignedRequest` with `Content-Type`); `AddPhoto` verifies the object
    exists with an accepted type and stores metadata; `PhotoURLs` signs a GET
    per photo. Deleting a photo, incident (`DeleteIncident`), or batch
    (`Batch.Delete`, by key prefix) deletes DB rows first, then objects.
  - `Catalog` is read-only: `List*` with filter (trimmed name search; hops also
    by alternative name; yeasts also by alternative name and product code),
    `Get*` by slug, `ListGlassware`, and `DefaultGlassware` (glass for a recipe
    without a style).
- `internal/handler/...` & `internal/presenter`: HTTP handlers (`chi`,
  `go-playground/validator` via `handler.Validate` wrapping `ErrInvalidBody`;
  cross-field/unit rules stay in code) and JSON models (`internal/presenter`).
  - `internal/handler/logbook`: logbook endpoints mounted on
    `/api/batches/{batchID}` via `batch.WithSubroutes`.
  - `internal/handler/calculator`: stateless calculators (alcohol,
    refractometer, forced carbonation, priming, IBU, color, efficiency) mounted
    at `/api/calculators`; no use case, only `pkg/` formulas.
- `internal/repository/postgres`: sqlx on the pgx `database/sql` driver;
  schema-shaped entities live in `internal/repository/postgres/entity` (one
  file per entity in `snake_case`).
  - Values are stored in liters, grams, °C, bar, and °L; zero optional values
    (post-boil volume, yeast amount, starter, maltster, country) are `NULL`.
  - Recipes reference styles by `style.Style.Slug` and read ranges back;
    fermentables, hops and yeast reference catalog entries by `Slug` (empty for
    custom); `Recipe.Equipment.ID` is the profile copied from.
  - Batch number is computed in `INSERT` as next per recipe; zero dates are
    `NULL`.
  - `LogbookRepository` stores rows in `batch_step`, `batch_hop_addition`,
    `batch_misc_addition`, `batch_measurement`, `batch_event`,
    `batch_maturation`, `batch_maturation_addition`, `batch_incident`,
    `batch_incident_photo`, `batch_carbonation`, `batch_packaging`,
    `batch_conditioning`, and `batch_tasting`, deleted with the batch;
    unmeasured values are `NULL` (`0 °C` is a value).
  - Each recipe version is its own `recipe` row (`origin_id` is `NULL` in v1
    and read back as `COALESCE(origin_id, id)`).
  - `CatalogRepository` reads seeded catalogs; lists (tags, purposes, flavors,
    substitutes, pairings) use `ARRAY(...)` subqueries scanned by `textArray`;
    hop/yeast alternative names are `TEXT[]` searched with `unnest`; a style
    with `glassware_id NULL` reads the default glass (`glassware.is_default`,
    Shaker); searches use `ILIKE` via `likePattern` (wildcard-escaped).
- `internal/objectstore`: `Store`, implementing `usecase.PhotoStorage` on an
  S3-compatible bucket with `aws-sdk-go-v2` (path-style, static credentials,
  checksums only when required). `Open` creates the bucket when missing;
  presigned URLs point to `Config.Endpoint` so the app must reach it.
- `internal/layout`, `cmd/layout`: custom `go/analysis` analyzer checking the
  file layout rules that `golangci-lint` leaves out.
- `docker-compose.yml`: PostgreSQL 17 with `seed/` mounted into
  `/docker-entrypoint-initdb.d` (numeric prefixes set order) and RustFS
  (`storage`, S3 API on `:9000`, console on `:9001`, keys `gobrew` /
  `gobrew-secret`).
- `seed/`: `*_schema.sql` and `*_insert.sql` for styles, hops, fermentables,
  yeasts and glassware; `equipment_schema.sql`, `recipe_schema.sql`,
  `batch_schema.sql`, and `logbook_schema.sql` (no data). Generated files (do
  not edit by hand):
  - `fermentable_insert.sql` via `cmd/fermentablegen` from Brewer's Friend
    (`fermentable_pages.csv` extracted via `fermentablegen extract`).
  - `style_insert.sql` via `cmd/stylegen` from BJCP 2021 guidelines and
    `style_overrides.csv`.
  - `yeast_insert.sql` via `cmd/yeastgen` from beer-analytics
    (`yeast_pages.csv` extracted via `yeastgen extract`).
  - `hop_insert.sql` via `cmd/hopgen` from beer-analytics (`hop_pages.csv`
    extracted via `hopgen extract`), with countries from `hops.csv` and flavor
    categories from `flavors.csv`.

## Frontend Layout (`frontend/`)

Vite + React + TypeScript + Tailwind v4 app:

- `src/api`: typed fetch layer matching JSON shapes in `internal/presenter`.
- `src/lib`: pt-BR formatting, units in `localStorage`, TanStack Query hooks,
  batch grouping under recipes, `cn` helper (`src/lib/utils.ts`).
- `src/components`: `ui/` (shadcn, radix base, configured in `components.json`),
  `ferment/` (fermentation tab), `package/` (packaging & tasting tab),
  `catalog/` (glassware & catalog pages), `calculators/` (calculators page).
- `src/pages`: route-level pages.
- `src/styles.css`: Paper design tokens mapped to shadcn variables and Tailwind
  `@theme`.

Note: `npx shadcn add` installs a wrong `cn` npm package and imports it —
rewrite those imports to `@/lib/utils` and run `npm uninstall cn` (also
enforced by ESLint `no-restricted-imports`).

## Design (Paper) & Reference Documents

- **Paper wireframes** ("gobrew — Diário de bordo"):
  <https://app.paper.design/file/01M8Z4R81221QDTR8210TX3F4V/p-1-0>
  - Desktop: `01 Receitas`, `02 Dashboard da receita`, `03 Brassagem (D0)`,
    `04 Fermentação & maturação`, `05 Envase & degustação`,
    `09 Copos por estilo`.
  - Mobile: `06 Receitas`, `07 Dashboard`, `08 Brassagem rápida ("Nova medição")`.
  - Use the Paper MCP tools to inspect screens when a feature depends on them.
- **Reference docs**:
  - [`backend/README.md`](../backend/README.md): consolidated statement of all
    brewing formulas, sources, and logbook rules.
  - [`backend/seed/NOTES.md`](../backend/seed/NOTES.md): catalog data-quality
    notes and generator overrides.
  - Bear notes `"IBU Formulas"` and `"Fórmulas Simplificadas"`: user's
    reference notes kept in line with `backend/README.md` (read via
    `/Applications/Bear.app/Contents/MacOS/bearcli cat --title "<title>"`).
- **Pending work** is tracked in GitHub issues, not in repository files: the
  repository keeps only documentation of facts.

## Agent Customizations

Project-owned skills (such as `project-setup`), curated third-party skills
pinned in `skills-lock.json`, subagents, and hooks live canonically under
`.agents/{skills,agents,hooks}` and are symlinked into `.claude/` so they work
out of the box across clones and git worktrees in Antigravity, Claude Code, and
Codex. To add or update a third-party skill, run `npx skills add` or
`npx skills update` (or `make skills` to re-sync) and commit `skills-lock.json`,
`.agents/`, and `.claude/`.
