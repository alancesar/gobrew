.PHONY: build test cover lint fmt check vuln skills api web-install web-dev web-build web-test web-lint web-check db-up db-down db-reset test-integration \
	seed seed-styles seed-fermentables seed-hops seed-yeasts

DATABASE_URL ?= postgres://gobrew:gobrew@localhost:5432/gobrew?sslmode=disable
S3_ENDPOINT ?= http://localhost:9000
S3_ACCESS_KEY ?= gobrew
S3_SECRET_KEY ?= gobrew-secret
S3_BUCKET ?= gobrew-test
INGEST_DIR ?= tmp/ingest
BJCP_PDF_URL ?= https://www.bjcp.org/wp-content/uploads/2025/02/2021_Guidelines_Beer_1.25.pdf
BEER_ANALYTICS_RAW ?= https://raw.githubusercontent.com/scheb/beer-analytics/main/recipe_db/data

build:
	go build ./...

test:
	go test -race ./...

cover:
	go test -race -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out | tail -n 1

lint:
	golangci-lint run ./...
	go run ./cmd/layout ./...

fmt:
	golangci-lint fmt ./...

check: build lint test

vuln:
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

skills:
	npx skills install

api:
	DATABASE_URL='$(DATABASE_URL)' S3_ENDPOINT='$(S3_ENDPOINT)' S3_ACCESS_KEY='$(S3_ACCESS_KEY)' \
		S3_SECRET_KEY='$(S3_SECRET_KEY)' S3_BUCKET='$(S3_BUCKET)' go run ./cmd/api

db-up:
	docker compose up -d --wait

db-down:
	docker compose down -v

db-reset: db-down db-up

test-integration:
	DATABASE_URL='$(DATABASE_URL)' S3_ENDPOINT='$(S3_ENDPOINT)' S3_ACCESS_KEY='$(S3_ACCESS_KEY)' \
		S3_SECRET_KEY='$(S3_SECRET_KEY)' S3_BUCKET='$(S3_BUCKET)' \
		go test -race -count=1 ./internal/repository/... ./internal/objectstore/...

seed: seed-styles seed-fermentables seed-hops seed-yeasts

seed-styles:
	mkdir -p $(INGEST_DIR)
	@test -f $(INGEST_DIR)/2021_Guidelines_Beer_1.25.pdf || curl -fsSL -o $(INGEST_DIR)/2021_Guidelines_Beer_1.25.pdf '$(BJCP_PDF_URL)'
	@test -f $(INGEST_DIR)/guidelines.txt || uv run tools/pdftext.py $(INGEST_DIR)/2021_Guidelines_Beer_1.25.pdf $(INGEST_DIR)/guidelines.txt
	go run ./cmd/stylegen -text $(INGEST_DIR)/guidelines.txt

seed-fermentables:
	@if [ -n "$(HTML)" ]; then go run ./cmd/fermentablegen extract -html "$(HTML)"; fi
	go run ./cmd/fermentablegen

seed-hops:
	mkdir -p $(INGEST_DIR)
	@test -f $(INGEST_DIR)/hops.csv || curl -fsSL -o $(INGEST_DIR)/hops.csv '$(BEER_ANALYTICS_RAW)/hops.csv'
	@test -f $(INGEST_DIR)/flavors.csv || curl -fsSL -o $(INGEST_DIR)/flavors.csv '$(BEER_ANALYTICS_RAW)/flavors.csv'
	go run ./cmd/hopgen -csv $(INGEST_DIR)/hops.csv -flavors $(INGEST_DIR)/flavors.csv

seed-yeasts:
	go run ./cmd/yeastgen

web-install:
	cd web && npm install

web-dev:
	cd web && npm run dev

web-build:
	cd web && npm run build

web-test:
	cd web && npm test

web-lint:
	cd web && npm run lint

web-check: web-build web-lint web-test
