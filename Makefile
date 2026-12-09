.PHONY: help install build run test clean coverage fmt lint docker-build docker-run docker-compose-up docker-compose-down docker-push

# Variables
BINARY_NAME=footdb-server
GO=go
GOFLAGS=-v
PORT=8080
DB_PATH=./footdb.db
N ?= 30
PPS ?= 50
DOCKER_IMAGE=footdb
DOCKER_TAG=latest
REGISTRY=registry.gitlab.com/votre-groupe/footdb

help: ## Show this help message
	@echo "FootDB - Makefile Commands"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'

install: ## Install dependencies
	@echo "Installing dependencies..."
	$(GO) mod download
	$(GO) mod tidy
	@echo "Dependencies installed"

build: ## Build the server binary
	@echo "Building $(BINARY_NAME)..."
	$(GO) build $(GOFLAGS) -o bin/$(BINARY_NAME) cmd/server/main.go
	@echo "Build complete: bin/$(BINARY_NAME)"

## Cross-platform RUN_CMD: use PowerShell on Windows, POSIX env assignment elsewhere
ifeq ($(OS),Windows_NT)
RUN_CMD=powershell -NoProfile -Command "$$env:PORT='$(PORT)'; $$env:STORAGE_MODE='persistent'; $$env:DB_PATH='$(DB_PATH)'; & '$(GO)' run 'cmd/server/main.go'"
else
RUN_CMD=STORAGE_MODE=persistent DB_PATH=$(DB_PATH) PORT=$(PORT) $(GO) run cmd/server/main.go
endif

run: ## Run the server (persistent storage by default)
	@echo "Starting FootDB server on port $(PORT) with persistent storage (db=$(DB_PATH))..."
	@$(RUN_CMD)

test: ## Run all tests
	@echo "Running tests..."
	$(GO) test $(GOFLAGS) ./...
	@echo "All tests passed"

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	$(GO) test -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

coverage: test-coverage ## Alias for test-coverage

fmt: ## Format code
	@echo "Formatting code..."
	$(GO) fmt ./...
	@echo "Code formatted"

lint: ## Run linter (requires golangci-lint)
	@echo "Running linter..."
	@which golangci-lint > /dev/null || (echo "golangci-lint not installed. Run: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest" && exit 1)
	golangci-lint run ./...
	@echo "Linting complete"

vet: ## Run go vet
	@echo "Running go vet..."
	$(GO) vet ./...
	@echo "Vet complete"

clean: ## Clean build artifacts
	@echo "Cleaning..."
	rm -rf bin/
	rm -f coverage.out coverage.html
	$(GO) clean
	@echo "Clean complete"

dev: install ## Install deps and run server
	@make run

demo: ## Run a demo with sample data
	@echo "Starting server and loading demo data..."
	@make run &
	@sleep 2
	@echo "\nLoading demo data..."
	@curl -X POST http://localhost:$(PORT)/series -H 'Content-Type: application/json' -d '{"name":"match1.PSG.mbappe.speed_kmh","value_type":"float64"}' || true
	@curl -X POST http://localhost:$(PORT)/points -H 'Content-Type: application/json' -d '{"series":"match1.PSG.mbappe.speed_kmh","points":[{"ts":0,"value":28.5},{"ts":1,"value":30.2},{"ts":2,"value":29.8},{"ts":3,"value":31.5}]}' || true
	@echo "\n✓ Demo data loaded. Visit http://localhost:$(PORT)"

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .
	@echo "Docker image built: $(DOCKER_IMAGE):$(DOCKER_TAG)"

docker-run: ## Run Docker container
	@echo "Running Docker container..."
	docker run -d --name footdb -p $(PORT):8080 $(DOCKER_IMAGE):$(DOCKER_TAG)
	@echo "Container started at http://localhost:$(PORT)"

docker-stop: ## Stop Docker container
	@echo "Stopping Docker container..."
	docker stop footdb || true
	docker rm footdb || true
	@echo "Container stopped"

docker-push: ## Push Docker image to registry
	@echo "Pushing to registry..."
	docker tag $(DOCKER_IMAGE):$(DOCKER_TAG) $(REGISTRY):$(DOCKER_TAG)
	docker push $(REGISTRY):$(DOCKER_TAG)
	@echo "Image pushed to $(REGISTRY):$(DOCKER_TAG)"

docker-compose-up: ## Start services with Docker Compose
	@echo "Starting services with Docker Compose..."
	docker-compose up -d
	@echo "Services started"
	@echo "FootDB: http://localhost:$(PORT)"

docker-compose-down: ## Stop services with Docker Compose
	@echo "Stopping Docker Compose services..."
	docker-compose down
	@echo "Services stopped"

docker-compose-logs: ## Show Docker Compose logs
	docker-compose logs -f

docker-compose-monitoring: ## Start with monitoring (Prometheus + Grafana)
	@echo "Starting with monitoring stack..."
	docker-compose --profile monitoring up -d
	@echo "Services started"
	@echo "FootDB: http://localhost:$(PORT)"
	@echo "Prometheus: http://localhost:9090"
	@echo "Grafana: http://localhost:3000"

all: clean install test build ## Clean, install, test, and build

check: fmt vet test ## Format, vet, and test

ci: check build ## Run CI checks locally

## Initialize DB with realistic football data
## Usage: make init-data N=30 PPS=50
ifeq ($(OS),Windows_NT)
data-init:
	@powershell -NoProfile -Command "Write-Host 'Seeding $(N) series with $(PPS) points each into $(DB_PATH)'; & '$(GO)' run 'cmd/initdata/init.go' --series=$(N) --pps=$(PPS) --db='$(DB_PATH)'"
else
data-init:
	$(GO) run cmd/initdata/init.go --series=$(N) --pps=$(PPS) --db=$(DB_PATH)
endif

## Reset the database
ifeq ($(OS),Windows_NT)
data-reset:
	@echo "Resetting database at $(DB_PATH)..."
	@powershell -NoProfile -Command "Remove-Item -Force -ErrorAction SilentlyContinue '$(DB_PATH)'; New-Item -ItemType File -Force '$(DB_PATH)' | Out-Null; Write-Host 'Database reset complete'"
else
data-reset:
	@echo "Resetting database at $(DB_PATH)..."
	@rm -f $(DB_PATH)
	@touch $(DB_PATH)
	@echo "Database reset complete"
endif