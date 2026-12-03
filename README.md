# gobrew

[![Go Version](https://img.shields.io/github/go-mod/go-version/alancesar/gobrew)](https://go.dev/)

A homebrewing calculator library written in Go: immutable measurement types
with unit conversions, and brewing formulas such as bitterness (IBU), gravity,
color and alcohol.

## Getting started

Requirements: Go 1.26+ and, for linting,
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
| `pkg/recipe/...`  | Brewing formulas: alcohol, fermentables (gravity, color), hops (IBU).                                   |
| `pkg/numeric`     | Float formatting, rounding and comparison helpers.                                                      |

## IBU formulas

The formulas give an unrounded value; the API rounds it to the nearest integer.

### Gravity boiling

$$GB = sg$$

- *sg* = specific gravity at the end of the boil, before any water is added

`wort_gravity` already is the gravity of the boiling wort, so it is used as is.
It must not be scaled by *V<sub>b</sub>* / *V<sub>f</sub>*: that conversion
only applies to an original gravity measured after the top-up water is added.

### Gravity adjustment

$$GA = \max\left(0, \frac{GB - 1.050}{0.2}\right)$$

Worts at or below 1.050 need no adjustment.

### Rager

$$uf = \frac{18.11 + 13.86 \times \tanh\left(\frac{t-31.32}{18.27}\right)}{100}$$

$$IBU = \frac{uf \times w \times α \times 7462}{V_b \times (1 + GA)}$$

- *t* = boil time, in minutes
- *w* = hop weight, in ounces
- *α* = hop alpha acids, as a decimal fraction
- *V<sub>b</sub>* = final batch volume, in US gallons

### Daniels

Ray Daniels, *Designing Great Beers*, gives a utilization factor table for each
hop form:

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

### Tinseth

$$BF = 1.65 \times 0.000125^{(sg - 1)}$$

$$BTF = 1 - e^{-0.04 \times t}$$

$$IBU = \frac{α \times w \times 1000}{V_b} \times \frac{BF \times BTF}{4.15}$$

- *sg* = specific gravity at the end of the boil
- *t* = boil time, in minutes
- *α* = hop alpha acids, as a decimal fraction
- *w* = hop weight, in grams
- *V<sub>b</sub>* = final batch volume, in liters

Tinseth fitted the formula on whole hops and published no pellet factor, so
the hop form is ignored.
