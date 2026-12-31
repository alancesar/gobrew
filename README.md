<p align="center">
  <img src="docs/brand/icon.svg" alt="" width="128" height="128">
</p>

<h1 align="center">gobrew</h1>

<p align="center">
  <b>From the recipe to the first sip.</b><br>
  A homebrewing calculator and logbook: design the recipe, follow brew day and fermentation,<br>
  and compare every batch with what you planned.
</p>

<p align="center">
  <a href="https://github.com/alancesar/gobrew/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/alancesar/gobrew/actions/workflows/ci.yml/badge.svg?branch=main"></a>
  <img alt="Go 1.27" src="https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white">
  <img alt="PostgreSQL 17" src="https://img.shields.io/badge/PostgreSQL-17-4169E1?logo=postgresql&logoColor=white">
  <img alt="React" src="https://img.shields.io/badge/React-TypeScript-61DAFB?logo=react&logoColor=black">
  <img alt="Tailwind CSS 4" src="https://img.shields.io/badge/Tailwind_CSS-4-06B6D4?logo=tailwindcss&logoColor=white">
  <a href="LICENSE"><img alt="MIT License" src="https://img.shields.io/badge/license-MIT-b45309"></a>
</p>

<p align="center">
  <a href="#screens">Screens</a> ·
  <a href="#features">Features</a> ·
  <a href="#getting-started">Getting started</a> ·
  <a href="#your-data">Your data</a> ·
  <a href="#under-the-hood">Under the hood</a> ·
  <a href="#development">Development</a> ·
  <a href="#license">License</a>
</p>

The interface is in Brazilian Portuguese; the code and the docs are in English.

> gobrew is an independent project, not affiliated with the BJCP, Brewer's Friend, Beer Analytics or the Go project.

## Screens

![Fermentation of an IPA: gravity, attenuation and alcohol so far, the fermentation curve with its projection, and the timeline of events](docs/screens/fermentation.png)

| Recipes | Recipe |
|---|---|
| ![List of recipes with their gravity, alcohol, bitterness, color and latest batch](docs/screens/recipes.png) | ![A recipe's estimates checked against the ranges of its BJCP style](docs/screens/recipe.png) |
| **Brew day** | **Packaging and tasting** |
| ![Brew day: the steps, the boil additions and planned against actual values](docs/screens/brew-day.png) | ![Packaging: stable final gravity, priming sugar and the result of the batch](docs/screens/tasting.png) |

<sub>The recipes and batches in the images are made up.</sub>

## Features

- **Recipes checked against the style**: gravity, alcohol, color and bitterness, next to the BJCP 2021 ranges.
- **Four bitterness formulas**: Tinseth, Rager, Daniels and Garetz, side by side.
- **Brew day step by step**: boil additions, measurements and efficiency, planned against actual.
- **Fermentation you can follow**: readings, projected final gravity, dry hop, cold crash and maturation.
- **Packaging and tasting**: forced carbonation or priming, conditioning, scores and notes for next time.
- **Catalogs and calculators**: styles, hops, fermentables, yeasts and glasses, plus standalone calculators. Metric or US units.

## Getting started

You need Git, make, [Go](https://go.dev) 1.27+, [Node.js](https://nodejs.org) 22+ and Docker with Docker Compose.

```sh
git clone https://github.com/alancesar/gobrew.git
cd gobrew
make db-up             # PostgreSQL, loaded with the catalogs, and the photo storage
make frontend-install
```

Then start the API and the app, each in its own terminal:

```sh
make api               # http://localhost:8080
```

```sh
make frontend-dev      # http://localhost:5173
```

Open <http://localhost:5173> and:

1. Click **Nova receita**, choose a style and add the ingredients from the catalogs.
2. On the recipe's page, click **Novo lote** to plan or start a batch.
3. Fill in the **Brassagem**, **Fermentação** and **Envase & degustação** tabs as the beer progresses.

The containers use ports 5432, 9000 and 9001.

> **For local use only.** gobrew has no login, and the database and storage passwords are fixed in the repository. Do not expose it to the internet or to a network you do not trust.

## Your data

Recipes and batches live in PostgreSQL and photos in [RustFS](https://rustfs.com), both in Docker volumes on your computer.

> **Careful:** `make db-down` and `make db-reset` **delete** the volumes, with every recipe, batch and photo. To stop the containers and keep the data, run:
>
> ```sh
> docker compose -f backend/docker-compose.yml stop
> ```

Back up the recipes and batches:

```sh
docker compose -f backend/docker-compose.yml exec -T db pg_dump -U gobrew -Fc gobrew > gobrew.dump
```

Restore them, replacing the current data:

```sh
docker compose -f backend/docker-compose.yml exec -T db pg_restore -U gobrew -d gobrew --clean --if-exists < gobrew.dump
```

The dump does not include the photos, which are in the `gobrew_storage` volume.

## Under the hood

```mermaid
flowchart LR
    SRC["BJCP, Brewer's Friend,<br>Beer Analytics"] -. "generated SQL seed" .-> DB
    APP["App<br>React"] <--> API["HTTP API<br>Go, chi"]
    API <--> CORE["Domain and formulas<br>backend/pkg"]
    API <--> DB[("PostgreSQL 17")]
    API -- "presigned URLs" --> S3[("RustFS (S3)<br>photos")]
    APP -- "photos" --> S3
```

| Path | What it holds |
|---|---|
| [`backend/pkg/`](backend/pkg) | Measurement types, brewing formulas and the batch logbook, in plain Go |
| [`backend/internal/`](backend/internal) | HTTP handlers, PostgreSQL repositories and photo storage |
| [`backend/cmd/`](backend/cmd) | The API, the layout linter and the catalog generators |
| [`backend/seed/`](backend/seed) | Database schemas and generated catalogs |
| [`frontend/`](frontend) | The app: React, Vite, Tailwind CSS and shadcn/ui |
| [`docs/`](docs) | Architecture, conventions, decisions, logo and screens |

## Development

```sh
make check-all         # build, lint and unit tests of the backend and the app
make test-integration  # repository and storage tests; needs make db-up
```

The backend linter needs [golangci-lint](https://golangci-lint.run) v2. Issues and pull requests are welcome: use [conventional commits](https://www.conventionalcommits.org) and run `make check-all` before opening a pull request.

| Document | Covers |
|---|---|
| [Formulas](backend/README.md) | Every formula, with its source, and the logbook rules |
| [Architecture](docs/architecture.md) | Packages, commands and how the parts fit together |
| [Conventions](docs/conventions.md) · [Decisions](docs/decisions.md) | Code conventions and the reasons behind settled choices |
| [Catalog notes](backend/seed/NOTES.md) | Data quality of the catalogs and the corrections applied |
| [AGENTS.md](AGENTS.md) | Working rules for contributors and coding agents |

## License

The code is under the [MIT License](LICENSE). It does not cover third-party material:

| Material | Source | Terms |
|---|---|---|
| Styles in `backend/seed/` | [BJCP 2021 Style Guidelines](https://www.bjcp.org) | © BJCP, Inc. |
| Hops and yeasts in `backend/seed/` | [Beer Analytics](https://www.beer-analytics.com/), by Christian Scheb | [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/); hop countries and flavor categories from its [repository](https://github.com/scheb/beer-analytics), GPL-3.0 |
| Fermentables in `backend/seed/` | [Brewer's Friend](https://www.brewersfriend.com/) | Belongs to its owner |
| Agent skills in `.agents/skills/` | [samber/cc-skills-golang](https://github.com/samber/cc-skills-golang) and [shadcn/ui](https://github.com/shadcn-ui/ui) | MIT |

The catalogs were changed from their sources; [References](backend/README.md#references) lists all of them. The logo is inspired by the [Go gopher](https://go.dev/blog/gopher), designed by Renée French and licensed under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
