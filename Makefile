.PHONY: generate build run test lint

generate:
	go generate ./...

build:
	go build -o bin/api ./cmd/api

run:
	go run ./cmd/api

test:
	go test -race ./...

lint:
	go vet ./...
