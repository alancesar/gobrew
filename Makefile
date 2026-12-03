.PHONY: build run test lint fmt swagger

build:
	go build -o bin/gobrew .

run:
	go run .

test:
	go test -race ./...

lint:
	golangci-lint run ./...

fmt:
	golangci-lint fmt ./...

swagger:
	mkdir -p docs/dist
	redocly build-docs docs/specs/gobrew.yaml -t docs/template.hbs --output docs/dist/index.html
