.PHONY: build test cover lint fmt check check-all vuln skills api frontend-install frontend-dev frontend-build frontend-test frontend-lint frontend-check db-up db-down db-reset test-integration \
	seed seed-styles seed-fermentables seed-hops seed-yeasts

DATABASE_URL ?= postgres://gobrew:gobrew@localhost:5432/gobrew?sslmode=disable
S3_ENDPOINT ?= http://localhost:9000
S3_ACCESS_KEY ?= gobrew
S3_SECRET_KEY ?= gobrew-secret
S3_BUCKET ?= gobrew-test
# INGEST_DIR is relative to backend/, where the Go targets run.
INGEST_DIR ?= tmp/ingest
BJCP_PDF_URL ?= https://www.bjcp.org/wp-content/uploads/2025/02/2021_Guidelines_Beer_1.25.pdf
BEER_ANALYTICS_RAW ?= https://raw.githubusercontent.com/scheb/beer-analytics/main/recipe_db/data

build:
	cd backend && go build ./...

test:
	cd backend && go test -race ./...

cover:
	cd backend && go test -race -coverprofile=coverage.out ./...
	cd backend && go tool cover -func=coverage.out | tail -n 1

lint:
	cd backend && golangci-lint run ./...
	cd backend && go run ./cmd/layout ./...

fmt:
	cd backend && golangci-lint fmt ./...

check: build lint test

check-all: check frontend-check

vuln:
	cd backend && go run golang.org/x/vuln/cmd/govulncheck@latest ./...

skills:
	npx skills install

api:
	cd backend && DATABASE_URL='$(DATABASE_URL)' S3_ENDPOINT='$(S3_ENDPOINT)' S3_ACCESS_KEY='$(S3_ACCESS_KEY)' \
		S3_SECRET_KEY='$(S3_SECRET_KEY)' S3_BUCKET='$(S3_BUCKET)' go run ./cmd/api

db-up:
	cd backend && docker compose up -d --wait

db-down:
	cd backend && docker compose down -v

db-reset: db-down db-up

test-integration:
	cd backend && DATABASE_URL='$(DATABASE_URL)' S3_ENDPOINT='$(S3_ENDPOINT)' S3_ACCESS_KEY='$(S3_ACCESS_KEY)' \
		S3_SECRET_KEY='$(S3_SECRET_KEY)' S3_BUCKET='$(S3_BUCKET)' \
		go test -race -count=1 ./internal/repository/... ./internal/objectstore/...

seed: seed-styles seed-fermentables seed-hops seed-yeasts

seed-styles:
	cd backend && mkdir -p $(INGEST_DIR)
	@cd backend && test -f $(INGEST_DIR)/2021_Guidelines_Beer_1.25.pdf || curl -fsSL -o $(INGEST_DIR)/2021_Guidelines_Beer_1.25.pdf '$(BJCP_PDF_URL)'
	@cd backend && test -f $(INGEST_DIR)/guidelines.txt || uv run tools/pdftext.py $(INGEST_DIR)/2021_Guidelines_Beer_1.25.pdf $(INGEST_DIR)/guidelines.txt
	cd backend && go run ./cmd/stylegen -text $(INGEST_DIR)/guidelines.txt

seed-fermentables:
	@cd backend && if [ -n "$(HTML)" ]; then go run ./cmd/fermentablegen extract -html "$(abspath $(HTML))"; fi
	cd backend && go run ./cmd/fermentablegen

seed-hops:
	cd backend && mkdir -p $(INGEST_DIR)
	@cd backend && test -f $(INGEST_DIR)/hops.csv || curl -fsSL -o $(INGEST_DIR)/hops.csv '$(BEER_ANALYTICS_RAW)/hops.csv'
	@cd backend && test -f $(INGEST_DIR)/flavors.csv || curl -fsSL -o $(INGEST_DIR)/flavors.csv '$(BEER_ANALYTICS_RAW)/flavors.csv'
	cd backend && go run ./cmd/hopgen -csv $(INGEST_DIR)/hops.csv -flavors $(INGEST_DIR)/flavors.csv

seed-yeasts:
	cd backend && go run ./cmd/yeastgen

frontend-install:
	cd frontend && npm install

frontend-dev:
	cd frontend && npm run dev

frontend-build:
	cd frontend && npm run build

frontend-test:
	cd frontend && npm test

frontend-lint:
	cd frontend && npm run lint

frontend-check: frontend-build frontend-lint frontend-test
