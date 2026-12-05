# gobrew

[![Go Version](https://img.shields.io/github/go-mod/go-version/alancesar/gobrew)](https://go.dev/)

A homebrewing calculator library written in Go: immutable measurement types
with unit conversions, and brewing formulas such as bitterness (IBU), gravity,
color and alcohol.

## Getting started

Requirements: Go 1.27+ and, for linting,
[golangci-lint](https://golangci-lint.run/) v2.

```sh
make build        # compile every package
make test         # run the tests with the race detector
make lint         # run golangci-lint (configured in .golangci.yml)
```

## Project layout

| Path              | Contents                                                                                                |
|-------------------|---------------------------------------------------------------------------------------------------------|
| `pkg/measure/...` | Immutable measurement types (color, density, mass, pressure, temperature, volume) and unit conversions. |
| `pkg/recipe/...`  | Brewing formulas: alcohol, fermentables (gravity, color), hops (IBU), priming, styles (BJCP range check), yeast.  |
| `pkg/numeric`     | Float formatting, rounding and comparison helpers.                                                      |

## Gravity

`fermentable.List` estimates the gravities of a recipe from its fermentables.
The formulas give unrounded values.

**Efficiency** is the brewhouse efficiency **into the boil kettle**: the
fraction of the potential points (PPG × lb) of the mashed ingredients that
reaches the kettle. Losses after the boil are not part of it. Ingredients that
are not mashed (sugars, extracts) give all their points.

$$GU = \frac{\sum PPG \times lb \times (E \text{ if mashed})}{V}$$

- The **end-of-boil** (kettle) gravity spreads the points over the volume in
  the kettle at the end of the boil. It is the `wortGravity` the IBU formulas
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
	{PPG: 35, Quantity: mass.NewInPound(10), Mashed: true},
	{PPG: 46, Quantity: mass.NewInPound(1), LateAddition: true},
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

## IBU formulas

The formulas give an unrounded value; round it when presenting it. The formulas
follow Ray Daniels, *Designing Great Beers* (chapter 9), wherever the book
covers them.

### Usage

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

### Gravity boiling

$$GB = sg$$

- *sg* = specific gravity at the end of the boil, before any water is added

Daniels defines the boil gravity as the gravity of the wort in the kettle. For
a full boil it equals the original gravity; for a concentrated boil topped up
in the fermenter it is higher (the book's example: OG 1.040 boiled as 3 gal and
diluted to 5 gal gives 1.066 in the kettle). The end-of-boil gravity already is
that kettle gravity, so it is used as is and must not be scaled by a volume
ratio. The pre-boil volume plays no part.

### Gravity adjustment

$$GA = \max\left(0, \frac{GB - 1.050}{0.2}\right)$$

Worts at or below 1.050 need no adjustment.

### Rager

$$uf = \frac{18.11 + 13.86 \times \tanh\left(\frac{t-31.32}{18.27}\right)}{100}$$

$$IBU = \frac{uf \times w \times α \times 7462}{V_b \times (1 + GA)}$$

- *t* = boil time, in minutes
- *w* = hop weight, in ounces
- *α* = hop alpha acids, as a decimal fraction
- *V<sub>b</sub>* = final volume, in US gallons: the larger of the end-of-boil
  volume and the volume in the fermenter (Daniels). Water added after the boil
  dilutes the bitterness; wort lost after the boil does not concentrate it.

The tanh curve is a later fit to the stair-step utilization table Rager
published (*Zymurgy*, special issue 1990), not the table itself: at 60 minutes
the fit gives 30.8% where the table gives 30.0%. The constant 7462 comes with
that fit; Hall (*What's Your IBU*, *Zymurgy*, special issue 1997) uses the
table with 7489. The fit was kept on purpose: it has no jumps between one
minute and the next.

### Daniels

Ray Daniels, *Designing Great Beers*, table 9.3, gives a utilization factor for
each hop form:

| Boil time (min) | Whole hops | Pellets |
|-----------------|------------|---------|
| 0 – 9           | 0.05       | 0.06    |
| 10 – 19         | 0.12       | 0.15    |
| 20 – 29         | 0.15       | 0.19    |
| 30 – 44         | 0.19       | 0.24    |
| 45 – 59         | 0.22       | 0.27    |
| 60 – 74         | 0.24       | 0.30    |
| 75 or more      | 0.27       | 0.34    |

$$IBU = \frac{uf \times w \times α \times 7489}{V_b \times (1 + GA)}$$

Same variables as Rager.

With `HopConcentration: true` the denominator is also multiplied by the book's
hop concentration factor (table 9.5), which the book recommends when part of
the wort is boiled or the target is above 50 IBU:

$$HCF = \frac{V_b}{V_{boil}} \times \frac{IBU}{260} + 1$$

- *V<sub>boil</sub>* = volume at the end of the boil
- *IBU* = the "desired IBU": the total of every boil addition, solved by
  iteration because it depends on HCF. The same factor divides every addition.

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

Like Rager's, the tanh curve is a later fit to Garetz's stair-step table: it
gives 21.1% at 60 minutes where the table gives 20%. It was kept for the same
reason.

### Tinseth

$$BF = 1.65 \times 0.000125^{(sg - 1)}$$

$$BTF = 1 - e^{-0.04 \times t}$$

$$IBU = \frac{α \times w \times 1000}{V_b} \times \frac{BF \times BTF}{4.15}$$

- *sg* = specific gravity at the end of the boil
- *t* = boil time, in minutes
- *α* = hop alpha acids, as a decimal fraction
- *w* = hop weight, in grams
- *V<sub>b</sub>* = final volume, in liters (same rule as Rager)

Tinseth fitted the formula on whole hops and published no pellet factor, so
the hop form is ignored.

## Refractometer, BU:GU and priming

- **Pre-boil / OG refractometer reading:** `density.FromRefractometer(brix, wcf)`
  divides the Brix reading by the wort correction factor (typically 1.04) and
  returns a `Density` in Brix. Use `density.RefractometerCorrection` for
  readings of fermenting or finished beer.
- **BU:GU:** `hop.BUGU(ibu, og)` is `IBU ÷ ((OG − 1) × 1000)`; about 0.5 is
  balanced, higher is hoppier. An OG of 1.000 gives ±Inf.
- **Bottle priming:** `carbonation.PrimingSugar(target, highestTemp, beer,
  sugar)` returns the mass of `carbonation.Sucrose` or `carbonation.Dextrose`
  for a target volumes of CO₂, discounting the residual CO₂ left by
  fermentation (`carbonation.ResidualCO2`). This is not from Daniels; see
  TODO.md section 12.

## Style check

`style.Style` holds the BJCP 2015 vital statistics (OG, FG, IBU, SRM, ABV) as
optional ranges; a nil range means the guidelines give no figure. `Check`
compares a `style.Stats` with them and returns one verdict per statistic
(`Below`, `Within`, `Above` or `Unknown`); limits are inclusive.
`Result.InStyle` is true when no defined statistic is out of range.

```go
res := apa.Check(style.Stats{OG: og, FG: fg, Bitterness: ibu, Color: srm, AlcoholByVolume: abv})
if !res.InStyle() { /* res.Bitterness == style.Above, ... */ }
```

## Yeast

`yeast.Yeast` describes a strain: laboratory, product, form (dry or liquid),
attenuation range, fermentation temperature range and flocculation.
`ExpectedAttenuation` is the midpoint of the attenuation range, ready to feed
the fermentable gravity estimate; `InTemperatureRange` checks a fermentation
temperature.

## References

- Ray Daniels, *Designing Great Beers: The Ultimate Guide to Brewing Classic
  Beer Styles*. Boulder: Brewers Publications, 1996, 2000.
  ISBN 978-0-937381-50-2. Source of the gravity, color (MCU, chapter 7) and
  bitterness (chapter 9) formulas in `pkg/recipe`.
- Beer Judge Certification Program, *2015 Style Guidelines: Beer Style
  Guidelines*, edited by Gordon Strong and Kristen England. BJCP, Inc., 2015.
  Available at [bjcp.org](https://www.bjcp.org/). Source of the style
  catalog in `seed/` (vital statistics, entry instructions and tags).
