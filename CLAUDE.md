# CLAUDE.md

gobrew is a homebrewing calculator library in Go (module `gobrew`, Go 1.27):
immutable measurement types with unit conversions, and brewing formulas
(IBU, gravity, color, alcohol, priming). It also ships the PostgreSQL seed for
the ingredient and style catalogs. There is no HTTP API or app yet.

## Commands

```sh
make build   # go build ./...
make test    # go test -race ./...
make lint    # golangci-lint run ./... (v2, configured in .golangci.yml)
make fmt     # golangci-lint fmt ./...
```

## Layout

- `pkg/measure/...`: measurement types (color, density, length, mass,
  pressure, temperature, volume), unit conversions and unit systems
  (`system`: metric or US display units).
- `pkg/recipe/...`: brewing formulas: `alcohol`, `carbonation` (priming),
  `fermentable` (gravity, efficiency, color), `fermentation` (gravity
  projection), `hop` (IBU, BU:GU), `style` (BJCP range check), `yeast`.
- `pkg/numeric`: float formatting, rounding and comparison helpers.
- `seed/`: `*_schema.sql` and `*_insert.sql` for styles, hops, fermentables
  and glassware, generated from `../data/homebrew/*.json`.

## Formulas: decided rules

[README.md](README.md) ("Formula reference", "Gravity", "Color") is the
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

- [README.md](README.md): the formulas as they are now. Keep it consolidated:
  state rules and their sources, not how they were reached.
- [TODO.md](TODO.md): the decision log behind the formulas (sources checked,
  alternatives rejected, items still open). Read it only to revisit a
  decision or work on an open item; record new decisions there.
- [seed/TODO.md](seed/TODO.md): data-quality issues in the catalog sources
  and what was applied in the generated SQL.
- [ROADMAP.md](ROADMAP.md): what the wireframes ask for compared with what
  the repository has today, and the suggested order of work.
- Bear notes "IBU Formulas" and "Fórmulas Simplificadas": the user's
  reference notes, kept in line with the README. Read them with
  `/Applications/Bear.app/Contents/MacOS/bearcli cat --title "<title>"`.

## Design (Paper)

The "gobrew — Diário de bordo" wireframes live in Paper:
<https://app.paper.design/file/01M8Z4R81221QDTR8210TX3F4V/p-1-0>.
ROADMAP.md lists the screens (01–09) and maps them to features. Use the
Paper MCP tools to read them when a feature depends on a screen.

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
- Code, comments and docs are in English. Commits follow Conventional
  Commits (`feat:`, `fix:`, `docs:`, `chore:`, `test:`).
