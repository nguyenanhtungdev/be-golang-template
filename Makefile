.PHONY: build run test clean migrate-up migrate-down migrate-create migrate-force migrate-version \
         docker-build docker-run docker-stop docker-logs docker-restart \
         dev setup install-tools fmt lint tidy deps \
         db-up db-down db-restart db-logs db-shell db-import-sample \
         db-clear-users db-clear-all db-drop-tables db-reset db-fresh \
         quick-start api-test help up down restart

include .env
export

DOCKER_IMAGE=$(APP_NAME):latest
MIGRATE_PATH=migration
DB_URL=postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)
MIGRATE_BIN=$(HOME)/go/bin/migrate
POSTGRES_CONTAINER=postgres-dev

## Build Commands
build: ## Build the application
	@echo "Building application..."
	go build -o bin/$(APP_NAME) ./cmd/server

run: ## Run the application directly with Go
	@echo "Running application..."
	go run ./cmd/server

dev: ## Run with hot reload (requires air)
	@echo "Starting development server with hot reload..."
	air

build-run: build ## Build and run the application
	@echo "Running built application..."
	./bin/$(APP_NAME)

## Testing Commands
test: ## Run all tests
	@echo "Running tests..."
	go test -v ./...

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	go test -v -cover ./...

## Database Commands
db-up:
	@echo "Starting PostgreSQL container..."
	docker run --name $(POSTGRES_CONTAINER) -d \
		-e POSTGRES_USER=$(DB_USER) \
		-e POSTGRES_PASSWORD=$(DB_PASSWORD) \
		-e POSTGRES_DB=$(DB_NAME) \
		-p $(DB_PORT):5432 \
		postgres:15-alpine || docker start $(POSTGRES_CONTAINER)

db-down: 
	@echo "Stopping PostgreSQL container..."
	docker stop $(POSTGRES_CONTAINER) || true

db-restart: db-down db-up

db-logs: ## Show PostgreSQL container logs
	docker logs -f $(POSTGRES_CONTAINER)

db-shell:
	@echo "Connecting to PostgreSQL shell..."
	docker exec -it $(POSTGRES_CONTAINER) psql -U $(DB_USER) -d $(DB_NAME)

db-clear-all: ## Clear all data from all tables
	@echo "Clearing all data from all tables..."
	docker exec -i $(POSTGRES_CONTAINER) psql -U $(DB_USER) -d $(DB_NAME) -c "TRUNCATE TABLE users RESTART IDENTITY CASCADE;"

db-drop-tables: ## Drop all tables (dangerous!)
	@echo "Dropping all tables..."
	docker exec -i $(POSTGRES_CONTAINER) psql -U $(DB_USER) -d $(DB_NAME) -c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"

db-fresh: db-down db-up migrate-up db-import-sample ## Fresh database (restart container + migrations + sample data)
	@echo "Fresh database setup complete!"

## Migration Commands
migrate-up:
	@echo "Running migrations up..."
	@$(MIGRATE_BIN) -path $(MIGRATE_PATH) -database "$(DB_URL)" up

migrate-down: ## Rollback last migration
	@echo "Rolling back last migration..."
	@$(MIGRATE_BIN) -path $(MIGRATE_PATH) -database "$(DB_URL)" down 1

migrate-force: ## Force migration version (use: make migrate-force version=1)
	@echo "Forcing migration to version $(version)..."
	@$(MIGRATE_BIN) -path $(MIGRATE_PATH) -database "$(DB_URL)" force $(version)

migrate-version: ## Show current migration version
	@echo "Current migration version:"
	@$(MIGRATE_BIN) -path $(MIGRATE_PATH) -database "$(DB_URL)" version

migrate-create: ## Create new migration (use: make migrate-create name=add_users_table)
	@echo "Creating new migration: $(name)"
	@$(MIGRATE_BIN) create -ext sql -dir $(MIGRATE_PATH) $(name)

## Docker Commands
up:
	@echo "Starting all services with build..."
	docker compose up --build -d

up-only:
	@echo "Starting all services..."
	docker compose up -d

up-build: up 

down: ## Stop all docker-compose services (shortcut)
	@echo "Stopping all services..."
	docker compose down

restart: down up ## Restart all docker services (shortcut)

rebuild: down build-docker up ## Stop, rebuild Docker image, and start all services

docker-rebuild: rebuild ## Alias for rebuild

rb: rebuild ## Short alias for rebuild

build-docker: ## Build Docker image (shortcut)
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE) .

docker-build: build-docker

docker-run: up 

docker-stop: down 

docker-restart: restart 

docker-logs: 
	docker compose logs -f app

docker-logs-db: 
	docker compose logs -f postgres

## Setup Commands
setup: install-tools db-up migrate-up db-import-sample ## Complete project setup
	@echo "Project setup complete! You can now run 'make run' or 'make dev'"

quick-start: db-up migrate-up db-import-sample run ## Quick start: setup and run

install-tools: ## Install development tools
	@echo "Installing development tools..."
	go install github.com/cosmtrek/air@latest
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

## Code Quality Commands
fmt: ## Format Go code
	@echo "Formatting code..."
	go fmt ./...

lint: ## Run linter (requires golangci-lint)
	@echo "Running linter..."
	golangci-lint run

tidy: ## Tidy Go modules
	@echo "Tidying modules..."
	go mod tidy

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	go mod download

## Utility Commands
clean: ## Clean build artifacts and containers
	@echo "Cleaning up..."
	rm -rf bin/
	docker container prune -f
	docker image prune -f

api-test: ## Quick API test
	@echo "$(GREEN)Testing API endpoints...$(NC)"
	@echo "Health check:"
	@curl -s http://localhost:8080/health | jq . || echo "Health check failed"
	@echo "\nGet users:"
	@curl -s http://localhost:8080/api/v1/users | jq . || echo "Get users failed"

status: ## Show project status
	@echo "$(GREEN)=== Project Status ===$(NC)"
	@echo "Go version: $(shell go version)"
	@echo "PostgreSQL container: $(shell docker ps --filter name=$(POSTGRES_CONTAINER) --format 'table {{.Names}}\t{{.Status}}')"
	@echo "Migration version: $(shell $(MIGRATE_BIN) -path $(MIGRATE_PATH) -database "$(DB_URL)" version 2>/dev/null || echo "Not connected")"
	@echo "Server status: $(shell curl -s http://localhost:8080/health >/dev/null && echo "Running" || echo "Not running")"

help: ## Show this help message
	@echo "$(GREEN)Available commands:$(NC)"
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_-]+:.*##/ {printf "  $(GREEN)%-20s$(NC) %s\n", $$1, $$2}' $(MAKEFILE_LIST)
