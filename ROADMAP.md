# Roadmap

What the "gobrew — Diário de bordo" wireframes in Paper ask for, compared with
what the repository has today. Go paths (`pkg/`, `seed/`, `internal/`) are
relative to `backend/`; `TODO.md` is `backend/TODO.md`; the app is in
`frontend/`.

The wireframes are these screens:

- Desktop: 01 Receitas, 02 Dashboard da receita, 03 Brassagem (D0),
  04 Fermentação & maturação, 05 Envase & degustação, 09 Copos por estilo.
- Mobile: 06 Receitas, 07 Dashboard, 08 Brassagem rápida ("Nova medição").

They describe a full brewing logbook app. Today gobrew has the calculation
library (`pkg/measure`, `pkg/recipe`, `pkg/numeric`), the PostgreSQL seed
for the catalogs in `seed/` (styles, hops, fermentables, yeasts, glassware),
read with `usecase.Catalog`, the storage of recipes, equipment profiles,
batches and their logbook (`pkg/usecase`, `internal/repository/postgres`), with
the photos of the incidents in RustFS (`internal/objectstore`), and the six
waves of the HTTP API (`cmd/api`, `internal/router`, `internal/handler`,
`internal/presenter`, using `chi` and `go-chi/render`). The app in `frontend/` is built one wave per screen (section 5).

Legend: ✅ exists · 🟡 partial · ❌ missing. The number in brackets is the
screen.

## 1. Calculations (`pkg/`)

| Feature | State | Notes |
|---|---|---|
| OG / FG from fermentables, efficiency and attenuation (02) | ✅ | `fermentable.List.ExpectedGravity` |
| Pre-boil gravity (02, 03) | ✅ | `fermentable.List.ExpectedPreBoilGravity` |
| Color in SRM / EBC, Morey (02) | ✅ | `fermentable.List.ExpectedColor`, `color.Color` |
| Beer swatch, interpolated shade (02, 09) | ✅ | `color.Color.RGB8` |
| ABV, ABW, apparent attenuation (02, 04, 05) | ✅ | `alcohol.CalculateStrength` |
| IBU by Tinseth, Rager and Daniels (02 "Amargor por fórmula") | ✅ | `hop.Hops.ExpectedBitterness` |
| IBU by Garetz, with altitude (02, "em breve") | ✅ | `hop.GaretzMethod`, with `BitternessRequest.ElevationInMeters` |
| Refractometer with WCF (04, 08) | ✅ | `density.RefractometerCorrection` covers fermenting wort. `density.FromRefractometer` for unfermented wort (pre-boil reading in 08). The correction is Terrill's |
| Forced carbonation: pressure, temperature, altitude → vol CO₂ (05) | ✅ | `pressure.VolumesOfCarbonationAtElevation` |
| Bottle priming (05 "Garrafa · priming", "em breve") | ✅ | `carbonation.PrimingSugar` (not from the book, TODO.md item 12) |
| BU:GU ratio and the malty ↔ hoppy scale (02) | ✅ | `hop.BUGU`; the scale itself is presentation |
| GU and % of grist per fermentable (02) | ✅ | `fermentable.List.Contributions` |
| IBU per hop addition (02) | ✅ | `hop.Bitterness.Additions` |
| "No estilo" check against the BJCP ranges (02) | ✅ | `style.Style.Check`; loading styles from the seed is part of section 2 |
| Brewhouse efficiency "até aqui", from real volume and gravity (03) | ✅ | `fermentable.List.Efficiency`, `PreBoilEfficiency` |
| Fermentation projection down to the FG (04) | ✅ | `fermentation.Fit`, `Curve.GravityAt`, `Curve.TimeTo` |
| Metric / imperial toggle (all) | ✅ | `system.System.Units`, `To(unit)` on each measurement type; per-user storage is part of section 2 |

## 2. Domain model and persistence

- ✅ **Recipe** (02): `recipe.Recipe` holds the name, style, a copy of the
  equipment profile, fermentables (name, maltster, country), hops (variety,
  country; boil or dry hop), misc ingredients (`recipe.Misc`: finings,
  water agents, nutrients, spices, herbs, flavorings; an amount in grams,
  milliliters or items, used in the mash, boil, fermenters or at bottling;
  no catalog), yeast (strain, laboratory, product, amount, starter) and
  notes. `Recipe.Stats` gives every figure
  on screen 02 (OG, FG, pre-boil gravity, ABV, IBU per addition, color,
  BU:GU, GU and % of grist, style verdicts). Schema in
  `seed/recipe_schema.sql`. Stored with `usecase.Recipe` (create, get,
  list, update, delete) in `postgres.RecipeRepository`; the style is
  referenced by its slug and read back with its ranges, and each fermentable,
  hop and the yeast by the slug of its catalog entry (empty for a custom one).
- ✅ **Equipment profile** (02 "Trocar perfil"): `equipment.Profile` with
  final, pre-boil and end-of-boil volumes, efficiency, boil time, IBU
  formula and elevation. Schema in `seed/equipment_schema.sql`. Stored
  with `usecase.Equipment` (create, get, list, update, delete) in
  `postgres.EquipmentRepository`. A recipe keeps its copy of the values when
  the profile changes or is deleted; on delete it loses the reference.
- ✅ **Batch** (01, 02, 07): `batch.Batch` refers to its recipe and holds
  a number per recipe (#07), the planned, brew, packaging and completion
  dates, and notes. The status (Planejado, Brassagem hoje, Fermentando · Dn,
  Condicionando, Concluído) and the day Dn are derived from the dates
  (`Batch.Status`, `Batch.Day`), never stored. The "nota" of Concluído will
  come from the tasting (section 3). Schema in `seed/batch_schema.sql`.
  Stored with `usecase.Batch` (create, get, list, list by recipe, update,
  delete) in `postgres.BatchRepository`; the number is the next of its
  recipe. A recipe with batches cannot be deleted (`usecase.ErrInUse`).
- ✅ **Recipe vs. batch:** the recipe is the plan (ingredients and
  estimates); the batch is what happened, checked by measurement. A batch
  keeps no copy of the recipe: its expected values come from
  `Recipe.Stats`. So a recipe is edited or deleted only while no batch uses
  it: `usecase.Recipe.Update` on a recipe with batches stores a new version
  (`Recipe.Version`, `Recipe.Origin`), a recipe of its own, and the batches
  keep the version they brewed. `List` shows the latest version of each
  recipe, `ListVersions` all of them. A first version with later versions
  cannot be deleted (`usecase.ErrInUse`).
- ✅ **Pre-brew checklist** (02 "Antes da brassagem") and estimated cost:
  `Batch.Checklist(recipe)` gives the four items and `Checklist.Done` the
  "3 de 4". "Receita e metas definidas" is a valid recipe with a style, and
  the starter is "dispensado" for a dry yeast or a recipe without one: both
  come from the recipe. The batch stores only what is marked by hand
  (`IngredientsBought`, `StarterReady`) and `EstimatedCost`, in cents.
- ✅ **Catalogs** (sidebar "Catálogos"): styles, hops, fermentables, yeasts
  and glassware are read, never written, with `usecase.Catalog` in
  `postgres.CatalogRepository`, as the types of `pkg/catalog`. Each catalog
  is listed with a search by name (styles also by BJCP code, hops by
  alternative name, yeasts by alternative name and product code) and filters (style category
  and tag, hop purpose, flavor, flavor category and alpha level,
  fermentable category and type, yeast laboratory, type and form), and
  read by slug; a style comes with its whole BJCP sheet, tags, commercial
  examples and glass. The 435 hops come from beer-analytics' hop pages,
  with flavors, substitutes and pairings (`cmd/hopgen`); their acid ranges
  come from recipes, not growers' specifications (backend/seed/TODO.md). The 694
  yeasts come from beer-analytics' yeast pages, with their profiles and
  alternative names (`cmd/yeastgen`); the site gives one attenuation value
  (backend/seed/TODO.md). A
  recipe's yeast refers to its entry by slug. A fermentable's catalog name
  keeps its maltster ("BA Malt - Pilsen"), as Brewer's Friend gives it; the
  recipe stores the maltster on its own (`recipe.Fermentable.Maltster`).
- ✅ **Recipe search** (01 "Buscar receita, estilo ou ingrediente", 06):
  `usecase.Recipe.List` takes a `recipe.Filter`. Its search matches the
  recipe's name, its style's name or BJCP code, and the names the recipe
  stores for its fermentables, hops, misc ingredients and yeast (and the yeast's product
  code), so custom ingredients match too. Its style filter (the "Estilo"
  button) matches the style's slug. Only the latest version of each recipe is
  matched. The "Status" filter is derived from the batches and belongs to
  the app.
- ✅ **Glassware per style** (09): `style.glassware_id` is seeded for 83
  styles, from 17 glasses (5 of them without a style yet). The other 44, and a recipe without a style, are served in the
  default glass, the Shaker (caldereta, American pint), marked by
  `glassware.is_default`: a catalog style always has a glass
  (`Glassware.Default` tells which is the default), and
  `usecase.Catalog.DefaultGlassware` gives it for a recipe without a style.

## 3. Batch logbook (all ❌ unless noted)

The backend stores what was recorded and derives every comparison with the
recipe (`batch.NewReport`); the app owns the timer, the formatting and the
charts (TODO.md, item 17).

### Brew day (03, 08)

- ✅ The 7 steps, Preparação to Inoculação, each with a start and a
  completion time (`batch.StepLog`); the status, "4/7" and the time
  elapsed are derived (`BrewReport.Steps`, `StepsDone`, `Elapsed`).
- ✅ Boil schedule: the time each boil hop and boil misc ingredient of the
  recipe (Whirlfloc, nutrients) was added (`batch.HopAddition`,
  `batch.MiscAddition`, `BrewReport.Boil`). The timer, pause and "Concluir
  etapa" belong to the app.
- ✅ **Measurements** ("Registros do dia", "Nova medição"):
  `batch.Measurement`, with a time, a step, a description and any of a
  volume, temperature, pH and gravity (SG or refractometer Brix), recorded in
  any order.
- ✅ **Planned vs. actual**: pre-boil volume and gravity, post-boil volume,
  OG and fermenter volume, from the measurements marked with a `Point`, and
  the efficiency so far (`batch.BrewReport`). The refractometer WCF is
  `Batch.WortCorrection`.
- ✅ "A registrar depois": the points not measured yet (`BrewReport.Pending`)
  and the pitch event with the yeast details (`BrewReport.Pitch`: amount,
  generation, hydration, temperature).
- ✅ **Incidents** ("Registrar ocorrência ou foto"): see the fermentation
  incidents, below; an incident belongs to a stage, of the brew day or later.

### Fermentation and maturation (04)

- ✅ **Readings**: measurements of the fermentation stage with a gravity,
  after the OG (`FermentationReport.Readings`): day Dn, time, raw reading
  (its unit gives the instrument), corrected SG (Terrill against the OG),
  temperature, note.
- ✅ Summary: today's gravity, apparent attenuation and ABV so far against
  the planned ones, temperature against the yeast's range
  (`FermentationReport`).
- ✅ **Events** (`batch.Event`), planned over a range of days Dn and done
  with a start and an end time: inoculation (with the pitch details),
  krausen / blow-off, dry hop (a dry hop of the recipe, by index;
  "Registrar entrada" is its start time), diacetyl rest, cold crash. The
  status and the actual days are derived (`FermentationReport.Events`). An
  event in progress with a temperature sets the target temperature
  (`TargetTemperature`, `TargetEvent`).
- ✅ Fermentation curve: the readings and the projection down to the
  expected FG, from the pitch time, with the day it is done
  (`FermentationReport.Projection`, `DoneBy`), and the event bands from the
  events' days. The app draws it.
- ✅ **Maturation** (optional): `batch.Maturation` records vessel/racking
  (`primary`, `secondary` or `barrel`), wood barrel details (`Barrel`, for
  `barrel` only), start date (`StartedOn`), target duration (`Days`),
  temperature, explicit completion date (`EndedOn`) and notes, at most one per
  batch, stored in `batch_maturation` via `Logbook.SaveMaturation` and
  `DeleteMaturation`. `batch.MaturationAddition` records fruit, coffee,
  vanilla, oak or other additions during maturation (either linked to a
  `recipe.SecondaryMisc` by index or ad hoc, with `AddedAt`, optional
  `RemovedAt` and notes), stored in `batch_maturation_addition` via
  `AddMaturationAddition`, `UpdateMaturationAddition` and
  `DeleteMaturationAddition`. `MaturationReport` derives `Active`, `Status`
  (`pending`, `current`, `done` once `EndedOn` or `Batch.PackagedOn` is set),
  timeline dates/days/progress, resolved additions with contact days,
  maturation-stage gravity readings (corrected like fermentation readings), pH
  readings for sour beers (`PHReadings`, latest `PH`) and maturation
  temperature against target ±1 °C.
- ✅ **Incidents** ("Ocorrências"): `batch.Incident`, with a stage, a time
  (the day Dn is derived, `Report.Incidents`), a title, a description, a
  severity (low, medium, high) and any number of photos (`batch.Photo`). The
  photos live in an S3-compatible storage (RustFS in docker-compose.yml,
  `internal/objectstore`): the app asks for a presigned upload
  (`Logbook.RequestPhotoUpload`), sends the file itself, then records it
  (`Logbook.AddPhoto`, which checks the object is there and an image), and
  reads them with presigned URLs (`Logbook.PhotoURLs`). Deleting a photo,
  an incident or a batch deletes its files.

### Packaging and tasting (05)

- ✅ **End of fermentation**: two readings within half a point, at least
  two days apart, mark it "Estável" (`FermentationReport.Stability`). The FG
  is a measurement with the final `Point`, corrected like a reading and
  compared with the recipe's (`FermentationReport.FinalGravity`).
- ✅ **Carbonation**: `batch.Carbonation` records either forced carbonation
  in a keg (pressure, beer temperature, optional elevation override, days) or
  bottle priming (target vol CO₂, sugar, optional temperature and volume
  overrides, days), stored in `batch_carbonation` via `Logbook.SaveCarbonation`
  and `DeleteCarbonation`. `style.Style.Carbonation` holds the style's target
  vol CO₂ range (seeded from `seed/style_overrides.csv` for the 107 styles with
  fixed vital statistics). `CarbonationReport` computes the dissolved CO₂ or
  residual CO₂ and priming sugar (falling back to the recipe's equipment
  elevation, highest fermentation temperature measurement and fermenter/batch
  volume when omitted) and checks it against the style's range
  (`style.Style.CheckCarbonation`).
- ✅ **Packaging**: `batch.Packaging` records keg volume, bottles (`BottleCount`
  × `BottleSize`), optional losses (including explicit `0`) and batch label, at
  most one per batch, stored in `batch_packaging` via `Logbook.SavePackaging`
  and `DeletePackaging`. The packaging date stays on `Batch.PackagedOn`.
  `PackagingReport` reads `PackagedOn`, derives its day `Dn`, computes bottle
  and total packaged volumes, and falls back for omitted losses to the
  `FermenterPoint` volume minus the total packaged volume when non-negative.
- ✅ **Conditioning**: `batch.Conditioning` records optional target duration in
  days, conditioning temperature, explicit completion date (`EndedOn`) and
  notes, at most one per batch, stored in `batch_conditioning` via
  `Logbook.SaveConditioning` and `DeleteConditioning`. Conditioning starts on
  `Batch.PackagedOn`. `ConditioningReport` falls back to `Carbonation.Days` for
  omitted duration and to `Carbonation.Temperature` for forced carbonation,
  derives `ReadyOn` (`PackagedOn + Days`), `ElapsedDays`, `RemainingDays`,
  `Progress` in `[0, 1]`, and transitions to `done` when `EndedOn` or
  `Batch.CompletedOn` is set or `ReadyOn` is reached.
- ✅ **Batch result**: `ResultReport`, derived by `batch.NewReport` from the
  original gravity (measured `OriginalPoint`, else the recipe's planned OG) and
  the recorded `FinalPoint` (corrected as a reading), comparing planned vs.
  actual OG, FG, ABV, ABW and apparent attenuation (actual strength stays nil
  until `FinalPoint` is recorded or for degenerate OG values). Nothing new is
  stored; deltas belong to the app.
- ✅ **Tasting**: `batch.Tasting` records the optional tasting date
  (`TastedOn`), scores in `[0, 5]` for appearance, aroma, flavor, body and
  carbonation, an optional explicit overall score (`Overall`), impressions and
  "Na próxima vez" (`NextTime`), at most one per batch, stored in
  `batch_tasting` via `Logbook.SaveTasting` and `DeleteTasting`. `TastingReport`
  falls back to `Batch.CompletedOn` for an omitted tasting date, derives `Day`
  (`Dn`) and `DaysAfterPackaging`, and derives `Overall` as the unrounded
  arithmetic mean of the scored criteria when not overridden.

## 4. HTTP API (`cmd/api`, `internal/router`, `internal/handler`, `internal/presenter`)

Built with `github.com/go-chi/chi/v5` and `github.com/go-chi/render`, organized
into one handler package per resource under `internal/handler/`, shared JSON
response models under `internal/presenter/`, and delivered in 6 waves. Each
screen below is one activity showing every endpoint it consumes.

### Activities by screen

- ✅ **09 · Copos por estilo** (Wave 1): `GET /api/catalog/glassware`,
  `GET /api/catalog/glassware/default`, `GET /api/catalog/styles`,
  `GET /api/catalog/styles/{slug}` (style color ranges include SRM, EBC and RGB
  hex).
- ✅ **Sidebar · Catálogos** (Wave 1): `GET /api/catalog/styles[/{slug}]`,
  `GET /api/catalog/hops[/{slug}]`, `GET /api/catalog/fermentables[/{slug}]`,
  `GET /api/catalog/yeasts[/{slug}]`, `GET /api/catalog/glassware`,
  `GET /api/catalog/glassware/default`.
- ✅ **01 · Receitas (desktop)** (Waves 1–2): `GET /api/catalog/styles`;
  `GET /api/recipes` (`?search=&style=`), `POST /api/recipes`, `GET /api/batches`.
- ✅ **06 · Receitas (mobile)** (Wave 2): `GET /api/recipes`
  (`?search=&style=`), `GET /api/batches` (active batch cards and counters).
- ✅ **02 · Dashboard da receita (desktop)** (Waves 1–2): catalog lookups;
  `GET/PUT/DELETE /api/recipes/{recipeID}`,
  `GET /api/recipes/{recipeID}/versions`, `GET /api/recipes/{recipeID}/batches`,
  `GET/POST /api/equipment`, `GET/PUT/DELETE /api/equipment/{equipmentID}`,
  `POST /api/batches`, `GET/PUT/DELETE /api/batches/{batchID}`.
- ✅ **07 · Dashboard (mobile)** (Wave 2): `GET /api/recipes/{recipeID}`,
  `GET /api/recipes/{recipeID}/batches`, `GET /api/batches/{batchID}`.
- ✅ **Sidebar · Lotes** (Wave 2): `GET/POST /api/batches`,
  `GET/PUT/DELETE /api/batches/{batchID}`.
- ✅ **03 · Brassagem (D0)** (Waves 3–4): `GET /api/batches/{batchID}/log`,
  `GET /api/batches/{batchID}/report`,
  `PUT/DELETE /api/batches/{batchID}/steps/{stage}`,
  `PUT/DELETE /api/batches/{batchID}/hop-additions/{hopIndex}`,
  `PUT/DELETE /api/batches/{batchID}/misc-additions/{miscIndex}`,
  `POST/PUT/DELETE /api/batches/{batchID}/measurements[/{measurementID}]`
  (Wave 3), plus incidents and photos (Wave 4).
- ✅ **08 · Brassagem rápida (mobile)** (Waves 3–4):
  `GET /api/batches/{batchID}/report`,
  `PUT /api/batches/{batchID}/steps/{stage}`,
  `PUT /api/batches/{batchID}/hop-additions/{hopIndex}`,
  `PUT /api/batches/{batchID}/misc-additions/{miscIndex}`,
  `POST /api/batches/{batchID}/measurements` (Wave 3), plus incident photo
  upload (Wave 4).
- ✅ **04 · Fermentação & maturação** (Waves 3–4):
  `GET /api/batches/{batchID}/report`,
  `POST/PUT/DELETE /api/batches/{batchID}/measurements[/{measurementID}]`
  (Wave 3); `POST/PUT/DELETE /api/batches/{batchID}/events[/{eventID}]`,
  `PUT/DELETE /api/batches/{batchID}/maturation`,
  `POST/PUT/DELETE /api/batches/{batchID}/maturation/additions[/{additionID}]`,
  `POST/PUT/DELETE /api/batches/{batchID}/incidents[/{incidentID}]`,
  `POST /api/batches/{batchID}/incidents/{incidentID}/photos/upload`,
  `POST /api/batches/{batchID}/incidents/{incidentID}/photos`,
  `DELETE /api/batches/{batchID}/incidents/{incidentID}/photos/{photoID}`,
  `GET /api/batches/{batchID}/photos` (Wave 4).
- ✅ **05 · Envase & degustação** (Wave 5):
  `GET /api/batches/{batchID}/report`, `PUT /api/batches/{batchID}`,
  `PUT/DELETE /api/batches/{batchID}/carbonation`,
  `PUT/DELETE /api/batches/{batchID}/packaging`,
  `PUT/DELETE /api/batches/{batchID}/conditioning`,
  `PUT/DELETE /api/batches/{batchID}/tasting`.
- ✅ **Sidebar · Calculadoras** (Wave 6):
  `POST /api/calculators/alcohol`, `POST /api/calculators/refractometer`,
  `POST /api/calculators/carbonation/forced`,
  `POST /api/calculators/carbonation/priming`, `POST /api/calculators/ibu`,
  `POST /api/calculators/color`, `POST /api/calculators/efficiency`.

### Delivery waves

1. ✅ **Wave 1 — Foundation + Catalogs**: `internal/handler`, `internal/presenter`,
   `internal/router`, `cmd/api`, `internal/handler/catalog` (`/healthz`,
   `/api/catalog/...`). Unlocks Screen 09 and Catálogos sidebar.
2. ✅ **Wave 2 — Equipment, Recipes & Batches**: `internal/handler/equipment`,
   `internal/handler/recipe`, `internal/handler/batch` (plus `objectstore` in
   `cmd/api`, which now requires `S3_ENDPOINT`, `S3_ACCESS_KEY`,
   `S3_SECRET_KEY` and `S3_BUCKET`). Unlocks Screens 01, 02, 06, 07 and Lotes
   sidebar. A recipe is returned with its estimated statistics; updating a
   recipe that has batches stores and returns its next version; a batch is
   returned with its derived status, day Dn and pre-brew checklist
   (`GET /api/batches` leaves the checklist out); an unknown catalog slug,
   equipment profile or recipe is a 400.
3. ✅ **Wave 3 — Brew Day & Report**: `internal/handler/logbook` (log, report,
   steps, hop/misc additions, measurements), registered by
   `batch.WithSubroutes` on `/api/batches/{batchID}`. Covers core flows of
   Screens 03 and 08. Times are RFC 3339; measurements take liters, °C and a
   gravity in `sg` (default) or `brix`. The report holds only the `brew` section
   (steps, boil, planned vs. actual, efficiency, pending points); Wave 4 adds
   the fermentation, maturation and incident sections and the pitch event.
4. ✅ **Wave 4 — Fermentation, Maturation, Incidents & Photos**:
   `internal/handler/logbook` (events, maturation, maturation additions,
   incidents, presigned photo upload/confirm/delete/URLs). Completes Screens
   03, 04 and 08. Days are `YYYY-MM-DD`, times RFC 3339, temperatures °C. The
   app never sends a photo to the API: it asks for a presigned upload
   (`.../photos/upload`), sends the file to the storage, then records it with
   its key (`.../photos`); `GET /photos` gives the signed read requests (the
   `Host` header is left out). The log now holds the events, maturation and
   incidents, and the report adds `fermentation` (readings, projection
   sampled once a day, events, stability), `maturation` and `incidents`, and
   the `pitch` in `brew`.
5. ✅ **Wave 5 — Packaging, Carbonation, Conditioning & Tasting**:
   `internal/handler/logbook` (carbonation, packaging, conditioning, tasting),
   each a `PUT` that replaces the step and a `DELETE`, both answering 204.
   Completes Screen 05. Dates are `YYYY-MM-DD`, pressure in bar, temperatures
   in °C and volumes in liters (`keg_volume_l`, `bottle_size_l`, `losses_l`,
   `volume_l`); a `losses_l` of 0 is a value, left out it is derived. The
   priming sugar is `"sucrose"` or `"dextrose"`. The log now holds the four
   steps, and the report adds `carbonation` (dissolved CO₂ or residual CO₂ and
   priming sugar against the style's range), `packaging`, `conditioning`,
   `result` (planned vs. actual OG, FG, ABV, ABW and attenuation) and
   `tasting`.
6. ✅ **Wave 6 — Standalone Calculators**: `internal/handler/calculator`, a
   stateless handler (no use case, no storage) mounted at `/api/calculators`.
   Every endpoint is a `POST` answering unrounded values; volumes in liters,
   masses in grams, temperatures in °C, pressure in bar, fractions decimal.
   `alcohol` takes `og`/`fg` in SG (or `gravity_unit: "brix"`); `refractometer`
   takes `og_brix`, an optional `fg_brix` and `wort_correction` (1.04 when
   omitted); `carbonation/forced` and `carbonation/priming` (sugar
   `"sucrose"` or `"dextrose"`); `ibu` takes a method, the boil gravity and
   volumes and the hops, and answers total, per hop and BU:GU; `color` and
   `efficiency` take a grist (`pre_boil` picks the pre-boil reading). Inputs
   the formulas cannot handle (gravity outside 1–1.775, zero volumes, no hops
   or grist) are a 400. Completes the Calculadoras sidebar.

## 5. App (`frontend/`)

One wave per Paper screen. The app is Vite + React + TypeScript + Tailwind v4 +
shadcn/ui in `frontend/`, reading the HTTP API through the Vite proxy. The mobile
screens (06–08) are the responsive layout of the same app, not a separate one.
Until the API has users, preferences (metric / imperial, pt-BR) live in
`localStorage`.

| Wave | Screen | State | Scope |
|---|---|---|---|
| 1 | 01 · Receitas (desktop) | ✅ | App shell (sidebar, top bar, unit toggle), recipe list in list and grid views, search, Estilo and Status filters, counters, "Em andamento" block |
| 2 | 06 · Receitas (mobile) | ✅ | Responsive shell with bottom navigation and "+" button, active-batch cards and counters |
| 3 | 02 · Dashboard da receita (desktop) | ✅ | Stats, ingredients, IBU per addition, style check, versions, batch list of the recipe, pre-brew checklist, equipment profile; new recipe, duplicate recipe, new batch; the "Lotes" list of the sidebar |
| 4 | 07 · Dashboard (mobile) | ✅ | Responsive dashboard: back link, 2×3 stats grid, section rows that open the cards, stacked side cards and batch cards |
| 5 | 03 · Brassagem (D0) | ✅ | Steps, boil schedule, measurements, planned vs. actual, incidents |
| 6 | 08 · Brassagem rápida (mobile) | ✅ | "Nova medição", step and hop actions, photo upload |
| 7 | 04 · Fermentação & maturação | ✅ | Readings, projection chart, events, maturation |
| 8 | 05 · Envase & degustação | ✅ | End of fermentation and final gravity, carbonation (keg forced or bottle priming), packaging, conditioning, result, tasting |
| 9 | 09 · Copos por estilo | ✅ | Glassware by style, the colour scale, and the "Catálogos" pages (styles, hops, fermentables, yeasts) |
| 10 | Leftovers | 🟡 | ✅ "Calculadoras" page (API Wave 6). ❌ BeerXML import (parser and endpoint), server-side preferences if users are ever added |

Wave 1 notes: the "Status" filter and the "Último lote" column are derived in
the app from `GET /api/batches`. A batch refers to the recipe version it
brewed, so for a recipe past version 1 the app also reads
`/api/recipes/{id}/versions` to count and pick the last batch across versions.
"Nova receita" came in wave 3; "Importar BeerXML" is still disabled (wave 10, not done).

Wave 2 notes: below `lg` the page renders the mobile layout from the same
queries (header, search, Estilo / Status chips, "Em andamento" cards, compact
rows, bottom tab bar). The chips are not in the wireframe; they keep the wave 1
filters reachable. An active card reads the batch report: the current step and
the elapsed brew time on brew day (the step timer belongs to wave 5, so the
wireframe's "32 min" is the whole brew day so far), the gravity and temperature
while fermenting, the packaging date while conditioning. "Recentes" is a fixed
order (latest batch first). Lotes, Calcular, Catálogo and "+" were disabled
until waves 3, 9 and 10 (only Calcular still is). The Paper artboard 06 got the same details and three
state artboards (06b loading, 06c empty, 06d error).

Wave 3 notes: `/recipes/:id` (tab Lotes by `?tab=lotes`), `/recipes/new` and
`/batches`. The dashboard reads `GET /api/recipes/{id}` (stats, ingredients, style
ranges), `/versions`, `/batches` and `/batches/{id}/report`, and writes with
`PUT /api/recipes/{id}`: editing the equipment fields, adding, editing and
removing fermentables, hops and the yeast, and notes. A recipe with batches is
stored as its next version, and the app moves to it. "Duplicar" posts a copy,
"Novo lote" posts a batch, the pre-brew checklist marks "ingredientes" and
"starter" by hand and stores the cost, and "Excluir" shows the `ErrInUse` (409)
message. "Amargor por fórmula" calls `POST /api/calculators/ibu` once per
formula. The Envase tab came in wave 8 (Brassagem in wave 5, Fermentação in
wave 7). Misc ingredients are shown and removed but not added or edited, and the
"Trocar perfil" dialog only switches between existing profiles (the profile CRUD
is left out). The Paper file got the artboards 02b (loading), 02c (error), 02d
(not found), 02e (Lotes tab) and 02f (versions, row menu and edit row, add
ingredient, misc and notes, yeast and profile pickers, new batch, manual
checklist, new recipe, delete and its `ErrInUse` error).

Wave 5 notes: the "Brassagem" tab (`?tab=brassagem`) shows the brew day of the
latest batch of the recipe version, in three columns (steps; timer, boil
schedule and "Registros do dia"; "Previsto × real", "A registrar depois" and
incidents), from `GET /report` and `GET /log`. A planned batch shows "Iniciar
brassagem" (`PUT /batches/{id}` with `brewed_on` today); no batch shows a
prompt to create one. A step starts from the list or the "Iniciar" button and
"Concluir etapa" completes it and starts the next (`PUT /steps/{stage}`). The
timer counts from `started_at`; "Pausar" is kept by the app only, so a reload
forgets the pause. A boil addition is ticked with the current time (`PUT`
`/hop-additions` or `/misc-additions`, `DELETE` to untick) and shows its place
on the boil timer ("em 45:00"), not a clock time; the hint under each step is
fixed text. A measurement is added or edited in a dialog (click the row to
edit or delete); a point (pre-boil, post-boil, OG, fermenter) is offered once
per batch. An incident takes its photos through the presigned upload (ask,
send to the storage, record the key), and a failed photo keeps the saved
incident so a retry only resends photos; the photos are not shown yet, only
counted. Below `lg` the columns stack; the quick mobile screen is wave 6. The
Paper file got the artboard 03b (states and dialogs).

Wave 4 notes: below `lg` (`useIsMobile`) the recipe page shows a "‹ Receitas"
link, a 32 px title with the beer swatch, scrollable tabs, the stats in a 2×3
grid, and Fermentáveis, Lúpulos, Levedura and "Lote e equipamento" as rows with a
one-line summary (`lib/recipes.ts`) that open the same editing card in place
(`MobileSection`); the side cards stack below. The batches tab lists cards
instead of the table. The actions (versão, Duplicar, Novo lote) wrap under the
title instead of moving into a "…" menu. Misc and notes stay as cards.

Wave 6 notes: below `lg` the "Brassagem" tab shows `QuickBrew` instead of the
three columns: the batch pill with "etapa X de 7", a 7-segment progress bar, the
dark timer card (`StepTimer` with `compact`; "Pausar" and "Concluir etapa"), the
next boil addition with "Feito" (`PUT` hop or misc addition), and "Nova medição"
and "Ocorrência / foto" buttons; "Previsto × real", "A registrar depois", the day
log and the incidents follow below. `Dialog` is a bottom sheet below `lg`. In the
measurement dialog the gravity reading comes first and large, with its
instrument (SG or °Bx), and the other fields (step, time, point, description)
fold into "Mais detalhes"; a °Bx reading shows its SG next to it (`sgFromBrix`:
reading ÷ the batch's WCF, 1,04 by default), only as a preview: the API still
receives the raw °Bx. The incident photo input opens the camera
(`capture="environment"`). The wireframe's "previsto" under the SG is left out.

Wave 7 notes: `/recipes/:id?tab=fermentacao` shows `FermentTab` (lazy chunk) for the
last batch of the recipe version; without a batch, or while it is planned or in
brew day, an `Empty` points to the brew tab. Desktop is the main column (four
stats, the shadcn Chart curve with readings, the dashed projection, the
temperature on the right axis, event bands and "hoje", the readings table with
"Nova leitura") plus a 320 px column (events, optional maturation, incidents);
below `lg` the cards stack. Events are added, edited, deleted and have their
start and end recorded ("Registrar entrada/saída"); the maturation is a sheet
(vessel, barrel, start, days, temperature, end, notes) with additions and an
`AlertDialog` to delete. The API reports `maturation.active: true` with
`maturation: null` when additions exist without a step; the card then shows the
additions and "Definir etapa". A "final" point (FG) was added to the measurement
dialog, and the fermentation, maturation and conditioning stages to the stage
lists. shadcn is now real: `components.json` (radix, `radix-nova`),
`src/components/ui`, `src/lib/utils.ts`; `Dialog` wraps shadcn `Dialog`
(desktop) or `Sheet` (below `lg`), the recipe tabs are `Tabs`, and fields are
`Input`, `NativeSelect` and `Textarea`. Left out: collapsible sections on mobile,
a Switch for SG/°Bx and tooltips. The Paper file got the artboard 04b (states and
dialogs) and 04 follows the shadcn buttons and badges.

Wave 8 notes: `/recipes/:id?tab=envase` shows `PackageTab` (lazy chunk) for the
last batch of the recipe version, with the same waiting states as wave 7.
Desktop is a main column (1 · Confirmar o fim da fermentação, 2 · Carbonatar,
4 · Degustação) plus a 320 px column (the dark result card, 3 · Envasar,
Condicionamento); below `lg` the cards stack in step order. Step 1 shows the two
readings that mark the fermentation "Estável" and the final gravity, recorded
with the measurement dialog on the `final` point. Carbonation does both
methods, so the wireframe's "priming em breve" is gone: a `Tabs` switch between
"Barril · forçada" and "Garrafa · priming", the CO₂ ruler against the style's
range (`Ruler`, shared with the recipe dashboard) and, for priming, the sugar
mass; blank optional fields fall back to the report's values, shown as
placeholders. Packaging writes the date on the batch (`packaged_on`) and then
the step; removing the step keeps the date. "Concluir lote" in the
Condicionamento card sets `completed_on` to today: it is how the app finishes a
batch. Pressure and elevation follow the unit toggle (bar / psi, m / ft) and
bottle sizes are typed in ml or fl oz. Fields with a unit use the shadcn
`input-group` (new in `ui/`); notes and scores are read-only text and Tailwind
segments. Left out: clearing a packaging date, and a Switch for forced / priming
(the `Tabs` do it). Artboard 05 of the Paper file now follows the shadcn cards, badge, tabs and progress; the action buttons and the packaging, conditioning and tasting dialogs are not drawn there yet.

Wave 9 notes: `/catalog` (link "Catálogos" in the sidebar, "Catálogo" in the mobile
tab bar), with tabs in `?tab=`: Copos (screen 09), Estilos, Lúpulos, Fermentáveis
and Leveduras. Copos reads `GET /catalog/glassware` and `/catalog/styles` and groups
the styles by their glass in the app (`lib/glassware.ts`); the API lists the glasses
alphabetically, so the catalog's order (and the "01–17" numbers) is fixed in the app.
The default glass (Shaker) is not a card: the API gives the Shaker both to the styles
that recommend it and to those with no glass, so the "Padrão" block lists them all.
The silhouettes (`GlassSilhouette`) are drawn from a small profile per glass, not
the traced paths of the Paper file, and are filled with the mean colour of the
glass's styles (`srmColor`). "A cerveja muda com o EBC calculado" is a scale with a
style picker (default 18B) and six glasses between the style's lightest and darkest
colour. The four catalogs are read-only lists with a search (the API's), one filter
(style category, hop purpose, fermentable category, yeast laboratory; filled from the
unfiltered list and applied in the app), at most 150 rows shown, and a dialog
(`Dialog`, a sheet below `lg`) with the entry read by slug. Yeast temperatures follow
the unit toggle. Left out: deep links to an entry, more filters (flavor, alpha
level, tags) and the Paper artboards for the states of the catalog pages.

Wave 10 notes: `/calculators` (link "Calculadoras" in the sidebar, "Calcular" in the mobile
tab bar), tabs in `?tab=`: Álcool, Refratômetro, Carbonatação ("Barril · forçada" and
"Garrafa · priming" in a `Tabs`), IBU, Cor and Eficiência. Each form (`components/calculators`)
builds its request from the typed fields (`lib/calculators.ts`, pt-BR decimals) and sends it
with a "Calcular" button, so the API's `POST /api/calculators/*` answer is shown in the dark
card beside it, or its 400 message. Pressure, temperature, elevation, volume and mass fields
follow the unit toggle and go to the API in bar, °C, m, L and g. Color, efficiency and IBU
take rows (fermentables or hops) that can be filled from a catalog search. Below `lg` the
result card stacks under the form. Left out: BeerXML import (parser and endpoint) and the
Paper artboards (the wireframes have no Calculadoras screen).

## Suggested order

1. ✅ Library: BU:GU, GU and IBU per item, a Garetz `Method`, priming,
   pre-boil refractometer reading, a `Style` type with range checks, a
   `yeast` package, the fermentation projection (04), unit systems
   (metric / US). Nothing open in the library.
2. Domain model and persistence: ✅ recipe, equipment and batch (create,
   read, update, delete: types, schema, use cases and PostgreSQL
   repositories), recipe versions once a batch uses it, the pre-brew
   checklist and estimated cost, the brew-day logbook (steps, hop additions,
   measurements, planned vs. actual), glassware per style with a default
   glass, read-only catalogs (styles, hops, fermentables, yeasts,
   glassware), the recipe search of screen 01, the fermentation readings,
   summary and projection, the fermentation events, the incidents with
   their photos in object storage, the "misc" recipe ingredients (Whirlfloc,
   nutrients) and their boil additions, the end of fermentation and the
   final gravity, carbonation (keg forced or bottle priming, with the styles'
   target vol CO₂ ranges), packaging (keg volume, bottles × size, losses and
   batch label), conditioning (progress, duration, temperature, end date and
   notes), batch result (planned vs. actual OG → FG, ABV, ABW and apparent
   attenuation), tasting (criteria scores in `[0, 5]`, overall score
   override or mean, tasting date, impressions and next-time notes) and
   optional maturation (racking/vessel, wood barrel, additions and sour pH
   tracking). Nothing open in sections 2 or 3.
3. ✅ HTTP API (Waves 1–6), then 🟡 the web and mobile app (section 5, one wave per screen; waves 1–9 done, 10 only partly: calculators yes, BeerXML no).

## Code review: what can be fixed in code

A pass over `pkg/` against this roadmap and TODO.md (2026-12-04). All tests
pass today (`make test`). Items are grouped by kind; each names the file.

### Checked, no change needed

- **Refractometer (04, 08):** `density.RefractometerCorrection` is Sean
  Terrill's cubic formula; the six coefficients match his published ones. The
  "check" in section 1 is done. The WCF is applied only to Brix readings.
- **Forced carbonation (05):** `pressure.VolumesOfCarbonationAtElevation`
  uses the usual formula with the temperature in °F above freezing
  (`°C × 1.8`), and the barometric formula for altitude.
- **IBU constants:** Daniels' 7489 and table 9.3 (`daniels.go`), Garetz's
  `0.749 × U% × A%`, which equals `0.7489 × U% × A%` within 0.01%.

### Corrections to existing formulas

1. ✅ **Rager utilization** (`hop/rager.go`): the tanh curve
   `18.11 + 13.86 tanh((t − 31.32) / 18.27)` is a later fit, not Rager's
   table. It gives 30.8% at 60 min against the table's 30.0%, and the code uses
   7462 where Hall uses 7489. Either use the table or document where the fit
   comes from (TODO.md, item 9).
   *Done:* the fit and 7462 are kept on purpose and documented.
2. ✅ **Garetz utilization** (`hop/garetz.go`): same issue. The tanh fit gives
   21.1% at 60 min; Garetz's table gives 20%. *Done:* fit kept and documented.
3. ✅ **Garetz hopping rate factor** (`hop/garetz.go`): the factor is computed
   once from the total IBU of all additions. Hall applies it per addition,
   with that addition's own IBU, and gives a closed form that removes the
   iteration (TODO.md, items 7 and 9). Decide, then make Garetz and Daniels
   agree. *Done:* both use the total IBU (the book's "desired IBU", table
   9.5); Daniels applies it only with `BitternessRequest.HopConcentration`.
4. ✅ **Gravity and post-boil losses** (`fermentable/fermentable.go`):
   `ExpectedGravity` divides all the points by `batchSize` (the fermenter
   volume). If wort is left in the kettle, the gravity in the fermenter is the
   end-of-boil gravity, not higher. For example, 266 points ending the boil
   at 5.5 gal give 1.048 in the kettle and in the fermenter, but the library
   gives 1.053 for a 5 gal batch. That is only right if `efficiency` already
   counts the kettle losses (efficiency into the fermenter).
   `ExpectedPreBoilGravity` uses the same efficiency for the wort before the
   boil. Pick one definition of efficiency, document it, and add the
   end-of-boil volume as an input if needed. This also feeds the IBU, which
   takes the end-of-boil gravity. *Done:* efficiency into the kettle;
   `GravityRequest.PostBoilVolume`; `Gravity.PostBoil` feeds the IBU (TODO.md,
   item 11).
5. ✅ **Boil sugars before the boil** (`fermentable/fermentable.go`):
   `ExpectedPreBoilGravity` counts ingredients that are not mashed (sugars,
   extracts), which are usually added during the boil and are not in the
   pre-boil reading (03, 08). This needs a "when added" field, or excluding
   them from the pre-boil gravity. *Done:* `Fermentable.LateAddition`.

### Robustness

6. ✅ **Degenerate inputs give NaN or ±Inf:** `alcohol.CalculateStrength` with
   OG = 1.000 (attenuation is 0/0) or OG ≥ 1.775; `ExpectedGravity`,
   `ExpectedColor` and every IBU method with a zero volume; Garetz with a
   zero end-of-boil volume. These are fine for a library, but should be
   documented, or turned into errors once inputs come from users (app,
   section 4). *Done:* documented in each doc comment; errors are left for
   input validation in the app.
7. ✅ **Unknown IBU method returns 0** (`hop.Hops.ExpectedBitterness`): a typo in
   a stored "default IBU formula" (equipment profile) would show 0 IBU. Return
   an error, or validate `Method` when parsing. *Done:* `ErrUnknownMethod`
   and `ParseMethod`.

### API changes the roadmap needs

8. ✅ **IBU per addition (02):** each method sums inside a loop. Return a slice
   of per-addition values, and the total from it. This is also what
   per-addition hopping rate factors need (item 3).
9. ✅ **Garetz as a `Method` (02):** `ExpectedBitterness` takes no elevation.
   Move its inputs (gravity, volumes, method, elevation, later hop
   concentration) to a request struct, so adding inputs does not break every
   caller again. *Done:* `hop.BitternessRequest`.
10. ✅ **GU and % of grist per fermentable (02):** export a per-item breakdown
    (points, GU, % of the grist by weight and by points) instead of the
    private `points` total.
11. ✅ **Pre-boil refractometer reading (08):** add
    `density.FromRefractometer(brix, wcf)`, which returns `Brix ÷ WCF` for
    unfermented wort. Today a caller has to divide by hand.
12. ✅ **Small additions with known formulas:** BU:GU (`IBU ÷ ((OG − 1) × 1000)`);
    bottle priming (sugar for a target vol CO₂, from the residual CO₂ at the
    highest fermentation temperature); brewhouse efficiency from the measured
    volume and gravity (03), the inverse of `calculateGravity`. *Done:*
    `hop.BUGU`, `carbonation.PrimingSugar`, `fermentable.List.Efficiency`.
