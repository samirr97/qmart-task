.PHONY: help build up down logs test clean

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build all services
	docker-compose build

up: ## Start all services
	docker-compose up -d
	@echo "Waiting for services to be ready..."
	@sleep 10
	@echo ""
	@echo "Services are ready!"
	@echo "Products Service: http://localhost:8080"
	@echo "Inventory Service: http://localhost:8081"
	@echo ""
	@echo "Run 'make test' to run the test suite"

down: ## Stop all services
	docker-compose down

clean: ## Stop services and remove volumes
	docker-compose down -v

logs: ## Show logs from all services
	docker-compose logs -f

logs-products: ## Show logs from Products Service
	docker-compose logs -f products-service

logs-inventory: ## Show logs from Inventory Service
	docker-compose logs -f inventory-service

test: ## Run test suite
	@./test.sh

test-unit: ## Run unit tests only
	@./run_tests.sh

test-integration: ## Run integration tests (requires services to be running)
	@echo "Running integration tests..."
	@cd products-service && go test ./tests/integration/... -v
	@cd inventory-service && go test ./tests/integration/... -v

test-coverage: ## Run tests with coverage report
	@echo "Running tests with coverage..."
	@cd products-service && go test ./internal/... -coverprofile=coverage.out && go tool cover -html=coverage.out -o coverage.html
	@cd inventory-service && go test ./internal/... -coverprofile=coverage.out && go tool cover -html=coverage.html -o coverage.html
	@echo "Coverage reports generated: */coverage.html"

restart: ## Restart all services
	docker-compose restart

ps: ## Show running services
	docker-compose ps

health: ## Check health of all services
	@echo "Products Service:"
	@curl -s http://localhost:8080/api/health | jq '.' || echo "Service not available"
	@echo ""
	@echo "Inventory Service:"
	@curl -s http://localhost:8081/api/health | jq '.' || echo "Service not available"

dev-products: ## Run Products Service locally (requires PostgreSQL and Redis)
	cd products-service && \
	export DATABASE_URL="postgres://postgres:postgres@localhost:5432/products_db?sslmode=disable" && \
	export REDIS_URL="redis://localhost:6379" && \
	export PORT=8080 && \
	go run cmd/server/main.go

dev-inventory: ## Run Inventory Service locally (requires PostgreSQL)
	cd inventory-service && \
	export DATABASE_URL="postgres://postgres:postgres@localhost:5433/inventory_db?sslmode=disable" && \
	export PRODUCTS_SERVICE_URL="http://localhost:8080" && \
	export PORT=8081 && \
	go run cmd/server/main.go

stop-products: ## Stop Products Service (for testing)
	docker-compose stop products-service

start-products: ## Start Products Service
	docker-compose start products-service
