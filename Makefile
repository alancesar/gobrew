.PHONY: build test lint fmt db-up db-down test-integration

DATABASE_URL ?= postgres://gobrew:gobrew@localhost:5432/gobrew?sslmode=disable

build:
	go build ./...

test:
	go test -race ./...

lint:
	golangci-lint run ./...
	go run ./cmd/declorder ./...

fmt:
	golangci-lint fmt ./...

db-up:
	docker compose up -d --wait

db-down:
	docker compose down -v

test-integration:
	DATABASE_URL='$(DATABASE_URL)' go test -race -count=1 ./internal/repository/...
