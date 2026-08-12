.PHONY: bootstrap fmt vet test test-endpoints lint arch build run migrate migration-create db-up db-down rules help up swagger swag-init

.DEFAULT_GOAL := help

help: ## show this help
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "%-18s %s\n", $$1, $$2}'

bootstrap: ## install dev tools (golangci-lint, go-arch-lint)
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.64.8
	go install github.com/fe3dback/go-arch-lint@latest

fmt: ## format all Go code (gofmt)
	go fmt ./...

vet: ## run go vet
	go vet ./...

test: ## run all tests with the race detector
	go test -race ./...

test-endpoints: ## test all HTTP endpoints against a running API server (or auto-start)
	@./scripts/test-endpoints.sh --start-server

lint: ## golangci-lint (strict config in .golangci.yml)
	golangci-lint run ./...

arch: ## enforce hexagonal boundaries (go-arch-lint, .go-arch-lint.yml)
	go-arch-lint check

build: ## build the app binary into bin/
	mkdir -p bin && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -extldflags '-static'" -o bin/app .

run: build ## build and run with the in-memory store
	./bin/app

migrate: ## apply SQL migrations (needs DATABASE_URL)
	go run . migrate --dir migrations

migration-create: ## create a new migration file (usage: make migration-create NAME=add_user_table)
	@echo "Usage: make migration-create NAME=<migration_name>"
	@echo "Example: make migration-create NAME=add_user_indexes"
	@test -n "$(NAME)" || (echo "Error: NAME parameter is required" && exit 1)
	@./scripts/create-migration.sh migrations $(NAME)

db-up: ## start postgres via docker compose
	docker compose up -d db

db-down: ## stop postgres
	docker compose down db

up: ## run the full stack (db + api) via docker compose
	docker compose up --build

rules: ## regenerate agent rule files from scripts/rules/ (all harnesses)
	./scripts/rules/sync-rules.sh

swag-init: ## initialize swagger docs (first time setup)
	swag init -g main.go -o docs --parseDependency --parseInternal

swagger: ## regenerate swagger docs from handler annotations
	swag fmt -g main.go
	swag init -g main.go -o docs --parseDependency --parseInternal
