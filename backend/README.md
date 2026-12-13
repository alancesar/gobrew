# gobrew

[![Go Version](https://img.shields.io/github/go-mod/go-version/alancesar/gobrew?filename=backend/go.mod)](https://go.dev/)
[![License](https://img.shields.io/github/license/alancesar/gobrew)](../LICENSE)

A homebrewing calculator library written in Go: immutable measurement types
with unit conversions, and brewing formulas such as bitterness (IBU), gravity,
color and alcohol. It also stores recipes, equipment profiles and batches in
PostgreSQL.

## Getting started

The repository has two apps: `backend/` (Go; this file, `seed/`, `docker-compose.yml`) and `frontend/` (the web app). Run `make` from the repository root: the Go targets run in `backend/`, the app ones are `frontend-*`.

Requirements: Go 1.27+, Docker for the database, and for linting
[golangci-lint](https://golangci-lint.run/) v2. Node.js (`npx`) is optional and
only needed when adding or updating third-party agent skills.

```sh
make skills            # sync third-party agent skills with skills-lock.json
make build             # compile every package
make test              # run the tests with the race detector (database tests are skipped)
make cover             # run tests with coverage (writes coverage.out)
make lint              # run golangci-lint (.golangci.yml), then the file layout check (cmd/layout)
make fmt               # format Go files with golangci-lint fmt
make check             # build, lint and test
make vuln              # scan dependencies for reachable CVEs (govulncheck)
make db-up             # start PostgreSQL loaded with seed/ and RustFS (docker-compose.yml)
make db-reset          # recreate the database and storage volumes (db-down + db-up)
make test-integration  # run the repository and storage tests against them (DATABASE_URL, S3_*)
make db-down           # stop it and drop its volume
make frontend-install  # npm install in frontend/ (also frontend-dev, frontend-check)
make seed              # regenerate every seed/*_insert.sql (or seed-styles, seed-fermentables, seed-hops, seed-yeasts)
```

All agent skills — including `project-setup` (which guides fresh-clone
onboarding step by step) and the third-party skills pinned in
`skills-lock.json` — are committed in `.agents/skills/` and linked into
`.claude/skills/` for Antigravity, Claude Code and Codex, so fresh clones and
git worktrees work out of the box. Use `make skills` (`npx skills install`)
only if you need to re-sync them from `skills-lock.json`.

## Project layout

Paths below are relative to `backend/`; the app is in `../frontend/`.

| Path              | Contents                                                                                                |
|-------------------|---------------------------------------------------------------------------------------------------------|
| `pkg/measure/...` | Immutable measurement types (color, density, length, mass, pressure, temperature, volume), unit conversions and unit systems (`system`). |
| `pkg/recipe`      | The recipe (named ingredients, equipment, style) and its estimated vital statistics, from the subpackages. |
| `pkg/recipe/...`  | Brewing formulas: alcohol, equipment profile, fermentables (gravity, color), fermentation projection, hops (IBU), priming, styles (BJCP range check), yeast. |
| `pkg/batch`       | The batch: one brew of a recipe, with its number and dates; its status (planned, brew day, fermenting, conditioning, completed) and day Dn come from the dates. |
| `pkg/numeric`     | Float formatting, rounding and comparison helpers.                                                      |
| `pkg/usecase`     | Use cases that validate and store recipes, equipment profiles and batches (create, get, list, update, delete), with the repository interfaces. A recipe used by a batch is not changed: an update stores its next version. |
| `internal/repository/postgres` | PostgreSQL repositories for the use cases, with sqlx and the pgx driver; db entities in `internal/repository/postgres/entity`. |
| `seed/`           | PostgreSQL schema and data for the style, hop, fermentable, yeast and glassware catalogs, and the schema for equipment profiles, recipes and batches. |
| `cmd/stylegen`    | Generator of `seed/style_insert.sql` from the BJCP guidelines and `seed/style_overrides.csv` (see [Catalog ingestion](#catalog-ingestion)). |
| `cmd/fermentablegen` | Generator of `seed/fermentable_insert.sql` from Brewer's Friend's fermentables table, extracted into `seed/fermentable_pages.csv` (see [Catalog ingestion](#catalog-ingestion)). |
| `cmd/hopgen`      | Generator of `seed/hop_insert.sql` from beer-analytics' hop pages, extracted into `seed/hop_pages.csv`, with its `hops.csv` and `flavors.csv` (see [Catalog ingestion](#catalog-ingestion)). |
| `cmd/yeastgen`    | Generator of `seed/yeast_insert.sql` from beer-analytics' yeast pages, extracted into `seed/yeast_pages.csv` (see [Catalog ingestion](#catalog-ingestion)). |
| `internal/layout`, `cmd/layout` | Analyzer for the file layout golangci-lint does not check: declaration order, constructor names and where entities are declared (run by `make lint`). |

## Gravity

`fermentable.List` estimates the gravities of a recipe from its fermentables.
The formulas give unrounded values.

**Efficiency** is the brewhouse efficiency **into the boil kettle**: the
fraction of the potential points (PPG × lb) of the mashed ingredients that
reaches the kettle. Losses after the boil are not part of it. Ingredients that
are not mashed (sugars, extracts) give all their points.

$$GU = \frac{\sum PPG \times lb \times (E \text{ if mashed})}{V}$$

- The **end-of-boil** (kettle) gravity spreads the points over the volume in
  the kettle at the end of the boil. It is the `WortGravity` the IBU formulas
  take.
- The **original gravity** is the kettle gravity, diluted only if water is
  added after the boil: *V* is the larger of the end-of-boil volume and the
  batch size, as for the IBU (Daniels, chapter 9). Wort left in the kettle
  does not concentrate it. For example, 266 points ending the boil at 5.5 gal
  give 1.048 in the kettle and in a 5 gal fermenter.
- The **pre-boil** gravity spreads the points over the wort collected,
  leaving out the fermentables marked `LateAddition` (added during the boil,
  e.g. sugar).
- `FG = OG − (OG − 1) × attenuation`.

```go
grist := fermentable.List{
	{Category: fermentable.GrainCategory, PPG: 35, Quantity: mass.NewInPound(10)},
	{Category: fermentable.SugarCategory, PPG: 46, Quantity: mass.NewInPound(1), LateAddition: true},
}

g := grist.ExpectedGravity(fermentable.GravityRequest{
	Efficiency:     0.76,
	Attenuation:    0.75,
	PostBoilVolume: volume.NewInUSGallon(5.5), // zero means "same as BatchSize"
	BatchSize:      volume.NewInUSGallon(5),
})
// g.PostBoil and g.Original: 1.0567; g.Final: 1.0142

preBoil := grist.ExpectedPreBoilGravity(0.76, volume.NewInUSGallon(7)) // 1.038
```

The inverses give the efficiency a measured gravity implies:
`grist.Efficiency(kettleGravity, kettleVolume)` and
`grist.PreBoilEfficiency(preBoilGravity, wortCollected)` (NaN when nothing is
mashed). `grist.Contributions(efficiency)` returns each fermentable's points,
share of the grist by weight and by points, and its GU for a volume
(`Contribution.GravityUnits`).

Zero volumes are not checked and give ±Inf or NaN.

## Bitterness (IBU)

`hop.Hops.ExpectedBitterness` estimates the bitterness of each hop addition
with one of four methods: Rager, Daniels, Garetz or Tinseth. The values are
unrounded; round them when presenting them. The formulas follow Ray Daniels,
*Designing Great Beers* (chapter 9), wherever the book covers them; they are
listed under [Formula reference](#formula-reference).

```go
method, err := hop.ParseMethod("tinseth") // errors.Is(err, hop.ErrUnknownMethod)
if err != nil {
	return err
}

ibu, err := hops.ExpectedBitterness(hop.BitternessRequest{
	WortGravity: density.NewInSG(1.057),  // in the kettle, end of boil
	WortVolume:  volume.NewInUSGallon(6), // end of boil
	BatchSize:   volume.NewInUSGallon(5), // in the fermenter
	Method:      method,
	// ElevationInMeters: 762, // Garetz only
	// HopConcentration: true, // Daniels only
})
if err != nil {
	return err
}

fmt.Printf("%.1f IBU\n", ibu.Total())
for i, value := range ibu.Additions { // aligned with hops, 0 for dry hops
	fmt.Printf("hop %d: %.1f IBU\n", i, value)
}
```

`Additions` has one value per hop, in the order of the slice, and `Total()` returns
their sum. An unknown method returns an error wrapping `hop.ErrUnknownMethod`.
A zero volume gives ±Inf or NaN: the formulas divide by it.

## Formula reference

Every bitterness formula used by the library, plus the related ones a brewer
needs by hand (unit conversions, BU:GU, hop weight for a target). Gravity and
volume rules follow Daniels, *Designing Great Beers*, chapter 9. Formulas not
implemented by the library are marked as such.

### Units and constants

The formulas below use the units of the book:

- **Weight:** US avoirdupois ounces (1 oz = 28.35 g)
- **Volume:** US liquid gallons (1 gal = 3.785 L), not imperial gallons
- **Alpha acids:** decimal fraction (5% → 0.05), unless written *α%*
- **Specific gravity:** decimal ratio (1.050), not °Plato or gravity points
- **Time:** minutes
- **Utilization:** decimal fraction (24% → 0.24)
- **Result:** IBU ≈ mg/L of iso-alpha acids

The constant 7489 converts ounces per gallon to mg/L. With grams and liters
use 1000 instead (the library computes internally in metric). Rager's fit
comes with its own constant, 7462.

Every method has the same shape:

$$IBU = \frac{\text{utilization} \times \text{weight} \times α \times \text{unit constant}}{\text{volume} \times \text{gravity correction}}$$

### Unit conversions

| From             | To                       | Formula                                   |
|------------------|--------------------------|-------------------------------------------|
| grams            | US ounces                | g ÷ 28.35                                 |
| liters           | US gallons               | L ÷ 3.785                                 |
| percent          | decimal fraction         | % ÷ 100                                   |
| specific gravity | gravity points           | (sg − 1) × 1000, so 1.050 = 50 points     |
| specific gravity | °Plato (approx.)         | 259 − 259 ÷ sg, so 1.050 ≈ 12.3 °P        |
| °Plato           | specific gravity (approx.) | 259 ÷ (259 − °P)                        |

The library converts with `pkg/measure` (mass, volume, density in SG and
Brix); the °Plato approximation is not implemented.

### Final volume

$$V_b = \max(V_{kettle}, V_{fermenter})$$

- *V<sub>kettle</sub>* = volume in the kettle at the end of the boil
  (`WortVolume`)
- *V<sub>fermenter</sub>* = volume in the fermenter, after any water is added
  (`BatchSize`)

Daniels defines it as "the larger of the final volume of the boil kettle or
the total volume of wort in the fermenter". Water added after the boil dilutes
the bitterness; wort lost after the boil does not concentrate it. The pre-boil
volume plays no part. All four methods use it.

### Boil gravity

*GB* is the specific gravity of the wort **in the kettle at the end of the
boil**, before any water is added: the library's `WortGravity`, used as is.
When only the OG in the fermenter is known:

$$GB = \frac{(OG - 1) \times V_{fermenter}}{V_{kettle}} + 1$$

- **Full boil:** the volumes are equal, so *GB* = OG.
- **Concentrated boil topped up:** *GB* is higher than the OG. The book's
  example: OG 1.040 boiled as 3 gal and diluted to 5 gal gives 1.0667.
- A gravity measured in the kettle at the end of the boil already is *GB*: do
  not scale it again.
- The pre-boil volume and gravity play no part.

Rager's article uses the same rule (a 1.048 OG boiled as half the batch gives
1.096), so it applies to every method that takes *GB*.

### Gravity adjustment

$$GA = \max\left(0, \frac{GB - 1.050}{0.2}\right)$$

Worts at or below 1.050 need no adjustment; each 0.010 above it adds 0.05,
about 5% less IBU. Daniels writes the correction as
*C<sub>gravity</sub>* = 1 + *GA*, which "can never be less than 1.0"
(OG 1.090 → 1.2). Rager, Daniels and Garetz use it; Tinseth does not.

### Rager

$$uf = \frac{18.11 + 13.86 \times \tanh\left(\frac{t-31.32}{18.27}\right)}{100}$$

$$IBU = \frac{uf \times w \times α \times 7462}{V_b \times (1 + GA)}$$

- *t* = boil time, in minutes
- *w* = hop weight, in ounces
- *α* = hop alpha acids, as a decimal fraction

The curve is S-shaped, fastest around 31 minutes, and gives about 5% even at
0 minutes. It is a continuous fit to the stair-step utilization table Rager
published (*Zymurgy*, special issue 1990), so the result has no jumps between
one minute and the next; at 60 minutes it gives 30.8% where the table gives
30.0%. The constant 7462 belongs to the fit.

### Daniels

Equation IBU #1 of *Designing Great Beers*:

$$IBU = \frac{uf \times w \times α \times 7489}{V_b \times (1 + GA)}$$

The utilization factor comes from table 9.3, by hop form (`Hop.Form`):

| Boil time (min) | Whole hops | Pellets |
|-----------------|------------|---------|
| 0 – 9           | 0.05       | 0.06    |
| 10 – 19         | 0.12       | 0.15    |
| 20 – 29         | 0.15       | 0.19    |
| 30 – 44         | 0.19       | 0.24    |
| 45 – 59         | 0.22       | 0.27    |
| 60 – 74         | 0.24       | 0.30    |
| 75 or more      | 0.27       | 0.34    |

Same variables as Rager. Because the table works in steps, a boil time near a
boundary (59 → 60 min) changes the result abruptly.

#### Hop concentration factor (optional)

With `HopConcentration: true` the denominator is also multiplied by the book's
hop concentration factor (table 9.5, from Mark Garetz), which the book
recommends when part of the wort is boiled or the target is above 50 IBU:

$$HCF = \frac{V_b}{V_{boil}} \times \frac{IBU}{260} + 1$$

- *V<sub>boil</sub>* = volume at the end of the boil
- *IBU* = the "desired IBU": the total of every boil addition, solved by
  iteration because it depends on HCF. The same factor divides every addition.
- Example: full boil at 40 IBU → 1.15; at 20 IBU → 1.08.

It is off by default.

### Garetz

$$U = \max\left(0, 7.2994 + 15.0746 \times \tanh\left(\frac{t - 21.86}{24.71}\right)\right)$$

$$IBU = \frac{U \times α\% \times w \times 0.749}{V_b \times GF \times HF \times TF}$$

- *U* = utilization, in percent; *α%* = alpha acids, in percent
- *GF* = 1 + *GA*
- *HF* = *HCF* above, solved from the total IBU
- *TF* = elevation<sub>ft</sub> / 550 × 0.02 + 1, from `ElevationInMeters`
  (0 = sea level)
- other variables as Rager

As with Rager, the tanh curve is a continuous fit to Garetz's stair-step
table (21.1% at 60 minutes where the table gives 20%). Garetz's other factors
(hop form, storage, hop bag, yeast, filtration) are not applied.

### Tinseth

$$BF = 1.65 \times 0.000125^{(sg - 1)}$$

$$BTF = 1 - e^{-0.04 \times t}$$

$$IBU = \frac{α \times w \times 7489}{V_b} \times \frac{BF \times BTF}{4.15}$$

- *BF* = bigness factor: smaller as gravity rises (1.050 → 1.0528)
- *BTF* = boil time factor: 0 at 0 minutes, close to 1 for long boils
  (60 min → 0.9093); ÷ 4.15 scales it to the maximum utilization Tinseth
  observed
- *sg* = *GB*, the gravity in the kettle at the end of the boil, the same
  input as the other methods (Tinseth's own calculators used the post-boil
  gravity)
- *V<sub>b</sub>* = final volume (see above); other variables as Rager

Some references use the start or the average boil gravity instead, which
gives 1–2 IBU more; to reproduce them, pass that gravity as `WortGravity`.

The hop form is ignored: Tinseth fitted the formula on whole hops and
published no pellet factor. At 0 minutes the formula gives 0 IBU, which
underestimates whirlpool and hop stand additions.

### Utilization compared

Decimal utilization at a boil gravity of 1.050 (no gravity adjustment).

| Boil time (min) | Tinseth | Rager | Garetz | Daniels (whole) |
|-----------------|---------|-------|--------|-----------------|
| 0               | 0.000   | 0.051 | 0.000  | 0.05            |
| 5               | 0.046   | 0.057 | 0.000  | 0.05            |
| 10              | 0.084   | 0.067 | 0.006  | 0.12            |
| 15              | 0.114   | 0.082 | 0.032  | 0.12            |
| 20              | 0.140   | 0.105 | 0.062  | 0.15            |
| 30              | 0.177   | 0.171 | 0.121  | 0.19            |
| 45              | 0.212   | 0.269 | 0.184  | 0.22            |
| 60              | 0.231   | 0.308 | 0.211  | 0.24            |
| 90              | 0.247   | 0.319 | 0.223  | 0.27            |

### Reference example

1 oz of hops, 5% alpha acids, 60 minutes, full boil ending at 5 gal.

| OG    | Tinseth | Rager | Daniels (whole) | Daniels (pellets) |
|-------|---------|-------|-----------------|-------------------|
| 1.050 | 17.3    | 23.0  | 18.0            | 22.5              |
| 1.080 | 13.2    | 20.0  | 15.6            | —                 |

Tinseth penalizes high gravity the most.

### Multiple additions

$$IBU_{total} = \sum_i IBU_i$$

Each addition is computed with its own weight, alpha acids and boil time
(`Bitterness.Total`). Dry hops contribute no iso-alpha acids and give 0.

### Hop weight for a target IBU

Equation IBU #3 of the book, isolating *w* (not implemented by the library):

$$w = \frac{IBU_{target} \times V_b \times (1 + GA)}{uf \times α \times 7489}$$

Use 7462 for Rager. For Tinseth:
$w = IBU \times V_b \div \left(α \times 7489 \times \frac{BF \times BTF}{4.15}\right)$;
30 IBU at 5 gal, 5%, 60 min → 1.74 oz.

### BU:GU

$$BU{:}GU = \frac{IBU}{(OG - 1) \times 1000}$$

`hop.BUGU(ibu, og)`. 40 IBU in a 1.050 beer → 0.8. Roughly: below 0.5 tends to
taste malty, about 0.5 balanced, above 0.8 clearly bitter. An OG of 1.000
gives ±Inf.

### Limitations

None of the formulas accounts for wort pH, kettle geometry, boil vigor, hop
age (except Garetz's storage factor, not applied) or whirlpool time. Lab
measurements of the same beer can differ noticeably; use one formula
consistently so recipes stay comparable. Iso-alpha acids have a practical
solubility limit, often cited around 100 IBU; the hop concentration factor
accounts for part of it.

## Color

`fermentable.List.ExpectedColor(batchSize)` computes the malt color units of
the grist (Daniels, chapter 7) and converts them to SRM with Morey's equation:

$$MCU = \frac{\sum \text{malt color} \times lb}{V_{gal}}$$

$$SRM = 1.4922 \times MCU^{0.6859}$$

- *malt color* in °L or SRM (the same scale for malts, per the book; EBC ÷
  1.97)
- *V<sub>gal</sub>* = batch size, in US gallons
- SRM × 1.97 = EBC, both ways

Morey's equation is not from the book: it is the one used by most brewing
software. The book's own guidance is table 7.10, an approximate correlation;
Morey falls inside it up to about MCU 25 and runs slightly darker above.
Treat the result as an estimate: the process drives much of the color.

## Alcohol

`alcohol.CalculateStrength(og, fg)` returns the alcohol by volume and by
weight and the apparent attenuation, as decimal fractions:

$$ABV = \frac{76.08 \times (OG - FG)}{1.775 - OG} \times \frac{FG}{0.794} \div 100$$

$$ABW = \frac{ABV \times 0.789}{FG}$$

$$\text{attenuation} = \frac{OG - FG}{OG - 1}$$

- The ABV formula is more accurate than `(OG − FG) × 131.25` for strong
  beers.
- 0.789 g/mL is the density of ethanol at 20 °C (0.78924 in the *CRC
  Handbook of Chemistry and Physics*); the beer density is approximated by
  its final gravity.
- An OG of 1.000 makes the attenuation NaN; an OG of 1.775 or above makes the
  ABV infinite or invalid.

## Refractometer, BU:GU and priming

- **Pre-boil / OG refractometer reading:** `density.FromRefractometer(brix, wcf)`
  divides the Brix reading by the wort correction factor (typically 1.04) and
  returns a `Density` in Brix. Use `density.RefractometerCorrection` for
  readings of fermenting or finished beer.
- **BU:GU:** `hop.BUGU(ibu, og)`, see [BU:GU](#bugu).
- **Bottle priming:** `carbonation.PrimingSugar(target, highestTemp, beer,
  sugar)` returns the mass of `carbonation.Sucrose` or `carbonation.Dextrose`
  for a target volumes of CO₂, discounting the residual CO₂ left by
  fermentation (`carbonation.ResidualCO2`,
  `3.0378 − 0.050062·T + 0.00026555·T²` volumes with T in °F, the fit
  attributed to Michael L. Hall, *Brew by the Numbers*, *Zymurgy*, Summer
  1995). The sugar factors come from fermentation stoichiometry: 3.844 g/L
  of sucrose and 4.451 g/L of dextrose monohydrate per volume of CO₂
  (1 volume = 1.977 g/L), assuming complete fermentation. The result is
  never negative. This is not from Daniels.

## Style check

`style.Style` holds the BJCP 2021 vital statistics (OG, FG, IBU, SRM, ABV) as
optional ranges; a nil range means the guidelines give no figure. `Check`
compares a `style.Stats` with them and returns one verdict per statistic
(`Below`, `Within`, `Above` or `Unknown`); limits are inclusive.
`Result.InStyle` is true when no defined statistic is out of range.

```go
res := apa.Check(style.Stats{OG: og, FG: fg, Bitterness: ibu, Color: srm, AlcoholByVolume: abv})
if !res.InStyle() { /* res.Bitterness == style.Above, ... */ }
```

## Fermentation projection

`fermentation.Fit(readings, fg)` fits a curve to the gravity readings taken
since pitching (refractometer readings already corrected with
`density.RefractometerCorrection`) and projects it down to the expected final
gravity, `fg` (OG with the yeast's expected attenuation). The gravity above
the FG decays exponentially (first-order kinetics):

```text
G(t) = FG + (G₀ − FG) × e^(−k·t)        t in days since pitching
```

`G₀` and `k` come from a weighted least-squares line through `ln(G − FG)`
against `t`, with weights `(G − FG)²`, which undo the distortion the
logarithm gives readings near the FG. `G₀` is fitted, not the OG, so a lag
phase shifts the curve instead of skewing the rate.

- `Curve.GravityAt(t)` returns the projected gravity.
- `Curve.TimeTo(g)` returns when the curve reaches `g`. The curve never
  reaches the FG; ask for `FG + 0.001` to know when fermentation should be
  done.
- Readings at or below `fg` are left out of the fit. `ErrNotEnoughReadings`
  when fewer than two readings at different times remain;
  `ErrNotFermenting` when the gravity is not falling.

This is not from Daniels: the model is the usual first-order approximation
of attenuation over time, and it ignores temperature changes and the yeast
growth phase.

## Yeast

`yeast.Yeast` describes a strain: laboratory, product, form (dry or liquid),
attenuation range, fermentation temperature range and flocculation (low,
medium low, medium, medium high, high or very high).
`ExpectedAttenuation` is the midpoint of the attenuation range, ready to feed
the fermentable gravity estimate; `InTemperatureRange` checks a fermentation
temperature.

## Unit systems

`system.System` chooses the display unit of each quantity, so one preference
switches every measurement between metric and US customary units.
`System.Units` returns the preset:

| Quantity                  | `Metric` | `US`  |
|---------------------------|----------|-------|
| Volume (batch, wort)      | l        | gal (US) |
| Small volume (additions)  | ml       | fl. oz (US) |
| Mass (grains)             | kg       | lb    |
| Small mass (hops, salts)  | g        | oz    |
| Temperature               | °C       | °F    |
| Pressure                  | bar      | PSI   |
| Elevation                 | m        | ft    |

`Parse` reads `"metric"` or `"us"`; an unknown name gives `ErrUnknownSystem`.
Each measurement type converts for display with `To(unit)`, e.g.
`v.To(sys.Units().Volume).String()`. Formulas take measurement types and do
not depend on the system; elevation inputs stay in meters
(`length.Length.InMeters`).

There is no imperial system: the formulas use US units, and imperial volumes
remain available in `volume`. Color (SRM, EBC) and density (SG, Brix) depend
on the source or instrument, not on the system, and are left out.

## Batch logbook rules

`batch.NewReport` joins `Recipe.Stats` with what the logbook recorded and
derives every comparison; nothing derived is stored, and the app only
formats (deltas, colors, timer, charts).

- **Measurements:** one table. A measurement has a time, a stage (a brew-day
  step, fermentation, maturation or conditioning) and any of a volume, a
  temperature, a pH and a gravity. A *point* (pre-boil, post-boil, original,
  fermenter, final), at most one per batch, makes it the actual value of a
  planned one. A gravity in Brix is a refractometer reading, in SG a
  hydrometer reading; the wort correction factor belongs to the batch.
- **Efficiency so far:** from the end-of-boil gravity (the post-boil point,
  else the OG) and the post-boil volume; before that, from the pre-boil
  point.
- **Corrected gravity:** an unfermented Brix reading is Brix ÷ WCF. A Brix
  reading of fermenting beer goes through Terrill's formula against the raw
  OG measurement, else the recipe's planned OG; an SG reading is used as is.
- **Fermentation so far:** attenuation and ABV from the OG (measured, else
  planned) to the latest reading. The pitch time is the completion of the
  pitching step, else its start, else the time of the OG point, else of the
  first reading. The projection's FG comes from the measured OG with the
  yeast's expected attenuation, else the recipe's FG; a fit that fails gives
  no projection, not an error.
- **Events:** planned as a range of days Dn (both included), done as start
  and end times; the status comes from the times. One pitch and, per dry hop
  of the recipe, one event. An event in progress with a temperature (not the
  pitch) replaces the yeast's range with that temperature ±1 °C.
- **End of fermentation:** stable when two corrected gravities are within
  half a point (0.0005 SG) and at least two calendar days apart. The latest
  reading is compared with the most recent one that far back; the OG is
  never compared. The final gravity is the final point, corrected like a
  reading, and is not held back until the beer is stable.
- **Carbonation:** one record per batch, forced (keg) or priming (bottles).
  The style's target vol CO₂ range does not change `style.Style.Check`.
  Omitted inputs fall back to the recipe's equipment elevation, the highest
  fermentation temperature measured and the fermenter volume; without a
  fermentation temperature, the residual CO₂ and priming sugar stay nil.
- **Packaging:** the date is `Batch.PackagedOn`, not stored twice. Losses
  omitted are the fermenter volume minus the packaged volume, never negative
  and never from the recipe's planned volume; an explicit `0` is a value.
- **Conditioning:** starts on `Batch.PackagedOn`. Duration falls back to the
  carbonation's days, and temperature to the carbonation's for forced
  carbonation only. It is done when its end date or `Batch.CompletedOn` is
  set, or when the ready date is reached.
- **Maturation:** unlike conditioning, it is done only when its end date or
  `Batch.PackagedOn` is set; reaching the target duration leaves it current,
  with the progress clamped at 1. pH, gravity and temperature come from the
  maturation-stage measurements, with the temperature checked against the
  target ±1 °C.
- **Result:** needs the final point. Without a measured OG it uses the
  recipe's planned OG; an OG at or below 1.000 or from 1.775 leaves the
  actual strength nil.
- **Tasting:** scores are any finite value in [0, 5]; the overall score is
  the unrounded mean of the scored criteria unless set. An omitted tasting
  date is `Batch.CompletedOn`.

## Catalog ingestion

The catalog seed files (`seed/*_insert.sql`) are generated from external
sources by four CLI tools under `cmd/`. Do not edit the generated SQL files by
hand: update the snapshot or override CSV and re-run the generator. Known
data-quality quirks in the upstream sources are documented in
[seed/NOTES.md](seed/NOTES.md).

| Catalog      | Generator            | External source                               | Committed CSV(s)           | Generated SQL                 |
|--------------|----------------------|-----------------------------------------------|----------------------------|-------------------------------|
| Styles       | `cmd/stylegen`       | BJCP 2021 Style Guidelines PDF                | `seed/style_overrides.csv` | `seed/style_insert.sql`       |
| Fermentables | `cmd/fermentablegen` | Brewer's Friend fermentables HTML table       | `seed/fermentable_pages.csv` | `seed/fermentable_insert.sql` |
| Hops         | `cmd/hopgen`         | beer-analytics hop pages + `hops.csv` / `flavors.csv` | `seed/hop_pages.csv` | `seed/hop_insert.sql`         |
| Yeasts       | `cmd/yeastgen`       | beer-analytics yeast pages + `/yeasts/` index | `seed/yeast_pages.csv`     | `seed/yeast_insert.sql`       |

Store temporary downloads (PDF, HTML pages and upstream CSVs) outside the
repository (or in `backend/tmp/ingest`, which is gitignored) and run every `go run`
command from `backend/`.

To rebuild every `seed/*_insert.sql` from the committed CSVs (downloading and
caching the BJCP 2021 PDF and `hops.csv`/`flavors.csv` in `tmp/ingest` on the
first run):

```sh
make seed              # runs seed-styles, seed-fermentables, seed-hops and seed-yeasts
```

Individual targets are `make seed-styles`, `make seed-fermentables` (pass
`HTML=/path/to/fermentables.html` to refresh `seed/fermentable_pages.csv`
first), `make seed-hops` and `make seed-yeasts`. Remove `tmp/ingest` to force a
fresh download of cached upstream files. The full manual steps for each catalog
— including scraping fresh snapshots — are below.

### Styles (BJCP 2021)

`cmd/stylegen` reads the text extracted from the BJCP 2021 Style Guidelines PDF
and joins it with `seed/style_overrides.csv`, which holds the columns the
guidelines do not provide: stable `slug`, ISO 3166-1 alpha-3 `country`,
recommended `glassware`, and target `carbonation_min` / `carbonation_max`
(volumes of CO₂).

Extract the PDF text with `tools/pdftext.py` (PyMuPDF) via `uv`, then generate
`seed/style_insert.sql`:

```sh
mkdir -p /tmp/gobrew-ingest
curl -fsSL -o /tmp/gobrew-ingest/2021_Guidelines_Beer_1.25.pdf \
  https://www.bjcp.org/wp-content/uploads/2025/02/2021_Guidelines_Beer_1.25.pdf
uv run tools/pdftext.py \
  /tmp/gobrew-ingest/2021_Guidelines_Beer_1.25.pdf \
  /tmp/gobrew-ingest/guidelines.txt
go run ./cmd/stylegen -text /tmp/gobrew-ingest/guidelines.txt
```

Without `uv run`, create a local virtual environment once:

```sh
uv venv --python 3.14 .venv
uv pip install --python .venv "pymupdf~=2.2"
.venv/bin/python tools/pdftext.py \
  /tmp/gobrew-ingest/2021_Guidelines_Beer_1.25.pdf \
  /tmp/gobrew-ingest/guidelines.txt
```

Optional flags: `-overrides` (default `seed/style_overrides.csv`) and `-out`
(default `seed/style_insert.sql`).

### Fermentables (Brewer's Friend)

Save Brewer's Friend's fermentables table page as HTML (for example
`/tmp/gobrew-ingest/fermentables.html`), extract it into
`seed/fermentable_pages.csv`, and generate `seed/fermentable_insert.sql`:

```sh
# 1. Refresh the CSV snapshot from a newly saved HTML page
go run ./cmd/fermentablegen extract -html /tmp/gobrew-ingest/fermentables.html

# 2. Generate seed/fermentable_insert.sql (run this alone to rebuild from the committed CSV)
go run ./cmd/fermentablegen
```

Optional flags: `-out` on `extract` (default `seed/fermentable_pages.csv`);
`-pages` (default `seed/fermentable_pages.csv`) and `-out` (default
`seed/fermentable_insert.sql`) on generate.

### Hops (beer-analytics)

`cmd/hopgen` combines the scraped hop pages (`seed/hop_pages.csv`) with
`hops.csv` (countries) and `flavors.csv` (flavor categories) from the
`scheb/beer-analytics` repository.

```sh
# 1. (Optional) Refresh seed/hop_pages.csv from the live sitemap
mkdir -p /tmp/gobrew-ingest/hop-pages
curl -s https://www.beer-analytics.com/sitemap.xml |
  grep -oE 'https://www.beer-analytics.com/hops/(aroma|bittering|dual-purpose)/[^/<]+/' |
  while read -r u; do
    curl -s "$u" -o "/tmp/gobrew-ingest/hop-pages/$(basename "$u").html"
    sleep 1
  done
go run ./cmd/hopgen extract -pages /tmp/gobrew-ingest/hop-pages

# 2. Download countries and flavor categories, then generate seed/hop_insert.sql
curl -fsSL -o /tmp/gobrew-ingest/hops.csv \
  https://raw.githubusercontent.com/scheb/beer-analytics/main/recipe_db/data/hops.csv
curl -fsSL -o /tmp/gobrew-ingest/flavors.csv \
  https://raw.githubusercontent.com/scheb/beer-analytics/main/recipe_db/data/flavors.csv
go run ./cmd/hopgen \
  -csv /tmp/gobrew-ingest/hops.csv \
  -flavors /tmp/gobrew-ingest/flavors.csv
```

Optional flags: `-out` on `extract` (default `seed/hop_pages.csv`); `-pages`
(default `seed/hop_pages.csv`) and `-out` (default `seed/hop_insert.sql`) on
generate.

### Yeasts (beer-analytics)

`cmd/yeastgen` extracts the individual yeast pages together with the `/yeasts/`
index page (which provides alternative search names) into
`seed/yeast_pages.csv`, then writes `seed/yeast_insert.sql`:

```sh
# 1. (Optional) Refresh seed/yeast_pages.csv from the live sitemap and yeast index
mkdir -p /tmp/gobrew-ingest/yeast-pages
curl -s https://www.beer-analytics.com/sitemap.xml |
  grep -oE 'https://www.beer-analytics.com/yeasts/(ale|lager|wheat|brett-bacteria|wine-cider)/[^/<]+/' |
  while read -r u; do
    curl -s "$u" -o "/tmp/gobrew-ingest/yeast-pages/$(basename "$u").html"
    sleep 1
  done
curl -s https://www.beer-analytics.com/yeasts/ -o /tmp/gobrew-ingest/yeasts.html
go run ./cmd/yeastgen extract \
  -pages /tmp/gobrew-ingest/yeast-pages \
  -index /tmp/gobrew-ingest/yeasts.html

# 2. Generate seed/yeast_insert.sql (run this alone to rebuild from the committed CSV)
go run ./cmd/yeastgen
```

Optional flags: `-out` on `extract` (default `seed/yeast_pages.csv`); `-pages`
(default `seed/yeast_pages.csv`) and `-out` (default `seed/yeast_insert.sql`)
on generate.

### Loading the seed into PostgreSQL

`docker-compose.yml` mounts `seed/*.sql` into `/docker-entrypoint-initdb.d`,
which PostgreSQL executes only when initializing an empty data volume. After
regenerating any seed file (or changing a schema), recreate the volume and run
the integration tests to verify the load:

```sh
make db-reset          # runs make db-down && make db-up
make test-integration
```

## References

- Ray Daniels, *Designing Great Beers: The Ultimate Guide to Brewing Classic
  Beer Styles*. Boulder: Brewers Publications, 1996, 2000.
  ISBN 978-0-937381-50-2. Source of the gravity, color (MCU, chapter 7) and
  bitterness (chapter 9) formulas in `pkg/recipe`.
- Jackie Rager, *Calculating Hop Bitterness in Beer*. *Zymurgy*, special
  issue 1990, pp. 53–54. Rager method and its boil gravity rule.
- Glenn Tinseth, *The Hop Page* (1995). Tinseth method.
- Mark Garetz, *Using Hops: The Complete Guide to Hops for the Craft
  Brewer*. HopTech, 1994. Garetz method (via Hall's survey).
- Michael L. Hall, *What's Your IBU*. *Zymurgy*, special issue 1997,
  pp. 54–67. Survey of the IBU methods, including Garetz's factors.
- Michael L. Hall, *Brew by the Numbers: Add Up What's in Your Beer*.
  *Zymurgy* vol. 18 no. 2, Summer 1995. Residual CO₂ fit.
- John Palmer, *How to Brew*, section 5.5 "Hop Bittering Calculations".
  Tinseth worked example (a test case).
- *CRC Handbook of Chemistry and Physics*. CRC Press. Density of ethanol at
  20 °C.
- Beer Judge Certification Program, *2021 Style Guidelines: Beer Style
  Guidelines*, by Gordon Strong with Kristen England. BJCP, Inc., 2021.
  [PDF](https://www.bjcp.org/wp-content/uploads/2025/02/2021_Guidelines_Beer_1.25.pdf).
  Source of the style catalog in `seed/` (descriptions, vital statistics,
  commercial examples, entry instructions and tags).
- Christian Scheb, *Beer Analytics* (<https://www.beer-analytics.com/>,
  CC BY-SA 4.0). Hop pages, yeast pages and yeast list: source of the hop
  and yeast catalogs in `seed/`.
- Christian Scheb, *beer-analytics* repository
  (<https://github.com/scheb/beer-analytics>, GPLv3). `hops.csv` and
  `flavors.csv`: the countries of the hops and the flavor categories in
  `seed/`.
- *Brewer's Friend*, fermentables table (<https://www.brewersfriend.com/>).
  Source of the fermentable catalog in `seed/`.
- *Calculadora de Cerveja* (<https://calculadoradecerveja.com/>),
  *Sr. Geladão* (<https://www.srgeladao.com.br/>) and the infographic
  *Cada um na sua*. Glasses recommended for each style, the `glassware`
  column of `seed/style_overrides.csv`.
- *BeerSmith*, *Brewer's Friend* and John Palmer (*How to Brew*) carbonation by
  style tables, cross-checked with the BJCP 2021 *Mouthfeel* descriptions.
  Target carbonation ranges (`carbonation_min`, `carbonation_max`, in volumes
  of CO₂) in `seed/style_overrides.csv`.

## License

The source code of `gobrew` is licensed under the [MIT License](../LICENSE).

The catalog datasets in `seed/` are derived from third-party sources and remain
subject to their original licenses and terms, listed in [References](#references).
