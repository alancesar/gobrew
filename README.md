# gobrew

[![Go Version](https://img.shields.io/github/go-mod/go-version/alancesar/gobrew)](https://go.dev/)

A homebrewing calculator written in Go: unit conversions for brewing
measurements and an HTTP API that estimates recipe values such as bitterness
(IBU).

## Getting started

Requirements: Go 1.26+ and, for linting,
[golangci-lint](https://golangci-lint.run/) v2.

```sh
make run          # serve the API on :8080
make test         # run the tests with the race detector
make lint         # run golangci-lint (configured in .golangci.yml)
make build        # build bin/gobrew
```

### Configuration

| Environment variable | Default | Description                    |
|----------------------|---------|--------------------------------|
| `PORT`               | `8080`  | Port the HTTP server binds to. |

The server logs JSON to stdout and shuts down gracefully on `SIGINT`/`SIGTERM`.

## API

The OpenAPI spec lives in [`docs/specs/gobrew.yaml`](docs/specs/gobrew.yaml)
(`make swagger` renders it with Redocly).

### `POST /recipe/calculate/bitterness`

Estimates the bitterness of the boil hop additions. Dry hopping additions are
accepted but do not add bitterness.

```sh
curl -s localhost:8080/recipe/calculate/bitterness -d '{
  "method": "tinseth",
  "wort_gravity": {"unit": "sg", "amount": 1.050},
  "wort_volume":  {"unit": "l",  "amount": 20},
  "batch_size":   {"unit": "l",  "amount": 23},
  "hops": [{
    "quantity": {"unit": "g", "amount": 30},
    "alpha_acids": 0.12,
    "form": "pellet",
    "application": {"type": "boil", "duration": 60}
  }]
}'
```

```json
{"method":"tinseth","ibu":36}
```

| Field          | Description                                                                         |
|----------------|-------------------------------------------------------------------------------------|
| `method`       | `tinseth`, `rager` or `daniels`.                                                    |
| `wort_gravity` | Gravity at the end of the boil.                                                     |
| `wort_volume`  | Volume at the end of the boil.                                                      |
| `batch_size`   | Optional. Final volume, when water is added after the boil. Defaults to `wort_volume`. |
| `hops[]`       | At least one addition. `alpha_acids` is a decimal fraction (`0.12` = 12%).          |

Invalid requests get a `400` listing every failed rule:

```json
{"error":"invalid request","details":["hops[0].form: oneof=pellet whole"]}
```

### Units

| Measure | Units                                                                                         |
|---------|-----------------------------------------------------------------------------------------------|
| Gravity | `sg` (specific gravity), `bx` (Brix)                                                          |
| Volume  | `ml`, `l`, US `gal`, `qt`, `pt`, `fl_oz`, imperial `imp_gal`, `imp_qt`, `imp_pt`, `imp_fl_oz` |
| Mass    | `mg`, `g`, `kg`, `lb`, `oz`                                                                   |
| Color   | `srm`, `ebc`, `l` (degrees Lovibond)                                                          |

## Project layout

| Path                    | Contents                                                          |
|-------------------------|-------------------------------------------------------------------|
| `main.go`               | HTTP server bootstrap.                                            |
| `pkg/handler`           | HTTP routes and handlers.                                         |
| `pkg/presenter`         | JSON request/response models, validation, conversion to domain.   |
| `pkg/measure/...`       | Immutable measurement types (color, density, mass, pressure, temperature, volume) and unit conversions. |
| `pkg/recipe/...`        | Brewing formulas: alcohol, fermentables (gravity, color), hops (IBU). |
| `pkg/numeric`           | Float formatting, rounding and comparison helpers.                |

## IBU formulas

### Gravity boiling

$$GB = \frac{(sg-1) \times V_b}{V_f} + 1$$

- *sg* = specific gravity at the end of the boil
- *V<sub>b</sub>* = final batch volume, in US gallons
- *V<sub>f</sub>* = wort volume at the end of the boil, in US gallons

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

| Boil time (min) | Utilization factor |
|-----------------|--------------------|
| 0 – 9           | 0.05               |
| 10 – 19         | 0.12               |
| 20 – 29         | 0.15               |
| 30 – 44         | 0.19               |
| 45 – 59         | 0.22               |
| 60 – 74         | 0.24               |
| 75 or more      | 0.27               |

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
