<img src="docs/brand/icon.svg" alt="gobrew logo: a gopher in a beer mug" width="160">

# gobrew

[![Go Version](https://img.shields.io/github/go-mod/go-version/alancesar/gobrew?filename=backend/go.mod)](https://go.dev/)
[![License](https://img.shields.io/github/license/alancesar/gobrew)](LICENSE)

A homebrewing calculator and brewing logbook: measurement types, brewing
formulas (IBU, gravity, color, alcohol, priming), the BJCP style and
ingredient catalogs, and recipes, batches and their logbooks.

| Folder                   | Contents                                                                                      |
|--------------------------|-----------------------------------------------------------------------------------------------|
| [`backend/`](backend/)   | Go module: calculators, use cases, HTTP API, PostgreSQL seed and schema. See its [README](backend/README.md) for the formulas. |
| [`frontend/`](frontend/) | The app: Vite + React + TypeScript + Tailwind.                                                |

Other documents: [AGENTS.md](AGENTS.md) (conventions for contributors and
agents). Pending work is tracked in GitHub issues.

## Getting started

Run `make` from this directory.

```sh
make db-up             # PostgreSQL (loaded with the seed) and RustFS, via Docker
make api               # HTTP API on :8080
make frontend-install  # once
make frontend-dev      # app on :5173, proxying /api to the API
make check             # backend: build, lint and test
make frontend-check    # frontend: build, lint and test
```

Requirements: Go 1.27+, Docker, [golangci-lint](https://golangci-lint.run/) v2
and Node.js. The full list of targets is in [AGENTS.md](AGENTS.md).

## License

[MIT](LICENSE)

The logo is inspired by the [Go gopher](https://go.dev/blog/gopher), designed by
Renée French and licensed under
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
