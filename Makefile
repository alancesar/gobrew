.PHONY: build test lint fmt db-up db-down test-integration

DATABASE_URL ?= postgres://gobrew:gobrew@localhost:5432/gobrew?sslmode=disable
S3_ENDPOINT ?= http://localhost:9000
S3_ACCESS_KEY ?= gobrew
S3_SECRET_KEY ?= gobrew-secret
S3_BUCKET ?= gobrew-test

build:
	go build ./...

test:
	go test -race ./...

lint:
	golangci-lint run ./...
	go run ./cmd/layout ./...

fmt:
	golangci-lint fmt ./...

db-up:
	docker compose up -d --wait

db-down:
	docker compose down -v

test-integration:
	DATABASE_URL='$(DATABASE_URL)' S3_ENDPOINT='$(S3_ENDPOINT)' S3_ACCESS_KEY='$(S3_ACCESS_KEY)' \
		S3_SECRET_KEY='$(S3_SECRET_KEY)' S3_BUCKET='$(S3_BUCKET)' \
		go test -race -count=1 ./internal/repository/... ./internal/objectstore/...
