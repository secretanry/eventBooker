.PHONY: help build run test clean docker-build docker-up docker-down migrate

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the application
	@echo "Building eventBooker..."
	@go build -o eventBooker .

run: ## Run the application
	@echo "Running eventBooker..."
	@go run .

test: test-unit test-repo test-integration ## Run all tests

test-unit: ## Run fast unit tests with mocks (no database required)
	@echo "Running unit tests with mocks (no database needed)..."
	@go test -v -short ./services -run "WithMocks"

test-repo: ## Run repository tests (requires PostgreSQL)
	@echo "Running repository tests (requires PostgreSQL)..."
	@docker-compose -f docker-compose.dev.yml up -d postgres
	@sleep 3
	@go test -v -race ./repositories/...
	@docker-compose -f docker-compose.dev.yml down

test-integration: ## Run integration tests (requires PostgreSQL)
	@echo "Running integration tests..."
	@docker-compose -f docker-compose.dev.yml up -d postgres
	@sleep 3
	@go test -v -race -run Integration ./...
	@docker-compose -f docker-compose.dev.yml down

test-coverage: ## Generate test coverage report
	@echo "Generating coverage report..."
	@go test -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

test-watch: ## Run tests in watch mode (requires gotestsum)
	@echo "Running tests in watch mode..."
	@gotestsum --watch

test-db-cleanup: ## Clean up test databases
	@echo "Cleaning up test databases..."
	@PGPASSWORD=password psql -h localhost -U postgres -c "SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname LIKE 'eventbooker_test%';" || true
	@PGPASSWORD=password psql -h localhost -U postgres -c "DROP DATABASE IF EXISTS eventbooker_test WITH (FORCE);" || true

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -f eventBooker
	@rm -f delayedNotifier
	@rm -f coverage.html coverage.out
	@rm -f app.log
	@find . -name "*.test" -delete
	@echo "✅ Build artifacts cleaned"

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	@docker build -t eventbooker:latest .

docker-up: ## Start development services with docker-compose
	@echo "Starting development services..."
	@docker-compose -f docker-compose.dev.yml up -d

docker-down: ## Stop development services
	@echo "Stopping development services..."
	@docker-compose -f docker-compose.dev.yml down

docker-logs: ## View development docker logs
	@docker-compose -f docker-compose.dev.yml logs -f

prod-up: ## Start production services (without rebuilding)
	@echo "Starting production services..."
	@docker-compose -f compose.yml up -d
	@echo "Waiting for services to be ready..."
	@sleep 8
	@echo "✅ Production services started!"
	@echo "   Application: http://localhost:8080"
	@echo "   Health: http://localhost:8080/health"

prod-down: ## Stop production services
	@echo "Stopping production services..."
	@docker-compose -f compose.yml down

prod-logs: ## View production docker logs
	@docker-compose -f compose.yml logs -f

prod-start: ## Build and start production services (single command - includes auto-migrations)
	@echo "═══════════════════════════════════════════════════════════"
	@echo "       Starting EventBooker Production Environment"
	@echo "═══════════════════════════════════════════════════════════"
	@echo ""
	@echo "1. Building Docker image..."
	@docker-compose -f compose.yml build
	@echo "   ✅ Image built"
	@echo ""
	@echo "2. Starting services (PostgreSQL + App)..."
	@echo "   Note: Database schema will auto-load on first start"
	@docker-compose -f compose.yml up -d
	@echo "   ✅ Services started"
	@echo ""
	@echo "3. Waiting for application to be ready..."
	@sleep 10
	@echo ""
	@echo "4. Health check..."
	@curl -s http://localhost:8080/health > /dev/null 2>&1 && echo "   ✅ Application is healthy!" || echo "   ⚠️  Application may still be starting (check logs)"
	@echo ""
	@echo "═══════════════════════════════════════════════════════════"
	@echo "              ✅ Production Ready!"
	@echo "═══════════════════════════════════════════════════════════"
	@echo ""
	@echo "🌐 Access Points:"
	@echo "   Web UI:      http://localhost:8080"
	@echo "   API Docs:    http://localhost:8080/swagger/index.html"
	@echo "   Health:      http://localhost:8080/health"
	@echo "   Metrics:     http://localhost:8081/metrics"
	@echo ""
	@echo "📋 Useful Commands:"
	@echo "   View logs:   make prod-logs"
	@echo "   Stop:        make prod-down"
	@echo "   Restart:     make prod-restart"
	@echo ""
	@echo "═══════════════════════════════════════════════════════════"

prod-restart: ## Restart production services
	@echo "Restarting production services..."
	@docker-compose -f compose.yml restart

prod-migrate: ## Run database migrations in production
	@echo "Running production database migrations..."
	@docker-compose -f compose.yml exec -T postgres psql -U postgres -d eventbooker -f /docker-entrypoint-initdb.d/schema.sql

migrate: ## Run database migrations (create tables)
	@echo "Running database migrations..."
	@PGPASSWORD=password psql -h localhost -U postgres -d eventbooker_dev -f database/schema.sql

migrate-create-db: ## Create database
	@echo "Creating database..."
	@PGPASSWORD=password psql -h localhost -U postgres -c "CREATE DATABASE eventbooker_dev;"

dev: ## Start development environment (single command)
	@echo "═══════════════════════════════════════════════════════════"
	@echo "        Starting EventBooker Development Environment"
	@echo "═══════════════════════════════════════════════════════════"
	@echo ""
	@echo "1. Starting PostgreSQL..."
	@make docker-up
	@sleep 5
	@echo "   ✅ PostgreSQL started"
	@echo ""
	@echo "2. Creating database and running migrations..."
	@PGPASSWORD=password psql -h localhost -U postgres -c "CREATE DATABASE eventbooker_dev;" 2>/dev/null || echo "   Database already exists"
	@PGPASSWORD=password psql -h localhost -U postgres -d eventbooker_dev -f database/schema.sql
	@echo "   ✅ Database ready"
	@echo ""
	@echo "3. Starting application..."
	@echo "   Application: http://localhost:8080"
	@echo "   Metrics: http://localhost:8081/metrics"
	@echo "   Swagger: http://localhost:8080/swagger/index.html"
	@echo ""
	@echo "═══════════════════════════════════════════════════════════"
	@make run

.DEFAULT_GOAL := help
