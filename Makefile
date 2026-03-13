.PHONY: help build run dev test clean migrate-up migrate-down docker-up docker-down docker-logs lint format

# Variables
BINARY_NAME=pm-api
BINARY_PATH=./bin/$(BINARY_NAME)
GO=go
GOFLAGS=-v

help: ## Display this help screen
	@grep -h -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

## Build & Development
build: ## Build the application
	$(GO) build $(GOFLAGS) -o $(BINARY_PATH) ./cmd/api

run: build ## Run the application
	$(BINARY_PATH)

dev: ## Run application in development mode (with hot reload using air)
	@which air > /dev/null || (echo "Installing air..." && $(GO) install github.com/cosmtrek/air@latest)
	air

## Dependencies
deps: ## Download dependencies
	$(GO) mod download

upgrade-deps: ## Update all dependencies
	$(GO) mod tidy
	$(GO) get -u ./...

## Testing
test: ## Run all tests
	$(GO) test -v -race -coverprofile=coverage.out ./...

test-unit: ## Run unit tests only
	$(GO) test -v -short ./...

test-coverage: test ## Run tests and display coverage
	$(GO) tool cover -html=coverage.out

## Code Quality
lint: ## Run linter (install: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	@which golangci-lint > /dev/null || (echo "golangci-lint not installed"; exit 1)
	golangci-lint run ./...

format: ## Format code
	$(GO) fmt ./...
	goimports -w .

vet: ## Run go vet
	$(GO) vet ./...

## Database
migrate-up: ## Run migrations up
	@which migrate > /dev/null || (echo "migrate CLI not installed. Download from https://github.com/golang-migrate/migrate"; exit 1)
	migrate -path ./migrations -database "postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)" up

migrate-down: ## Run migrations down
	@which migrate > /dev/null || (echo "migrate CLI not installed"; exit 1)
	migrate -path ./migrations -database "postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)" down

migrate-version: ## Show current migration version
	@which migrate > /dev/null || (echo "migrate CLI not installed"; exit 1)
	migrate -path ./migrations -database "postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)" version

## Docker
docker-up: ## Start Docker services (PostgreSQL)
	docker-compose up -d

docker-down: ## Stop Docker services
	docker-compose down

docker-logs: ## View Docker logs
	docker-compose logs -f postgres

docker-clean: ## Remove Docker containers and volumes
	docker-compose down -v

## Cleanup
clean: ## Clean build artifacts
	rm -rf bin/
	$(GO) clean

clean-all: clean docker-clean ## Clean everything including Docker containers

## Database Variables (from .env)
DB_HOST ?= localhost
DB_PORT ?= 5432
DB_USER ?= postgres
DB_PASSWORD ?= postgres
DB_NAME ?= pm_db
DB_SSLMODE ?= disable

.DEFAULT_GOAL := help
