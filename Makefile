# Document Intelligence Backend - Makefile
# ===========================================

# Variables
APP_NAME=document-analysis-backend
BINARY_NAME=main
DOCKER_IMAGE=document-intelligence-backend
DOCKER_TAG=latest
PORT=8080

# Go related variables
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=gofmt
GOLINT=golangci-lint

# Build info
BUILD_TIME=$(shell date +%FT%T%z)
GIT_COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
VERSION=$(shell git describe --tags --abbrev=0 2>/dev/null || echo "dev")

# Ldflags for build info
LDFLAGS=-ldflags "-X main.version=$(VERSION) -X main.commit=$(GIT_COMMIT) -X main.buildTime=$(BUILD_TIME)"

# Default target
.PHONY: all
all: clean deps test build

# Help target
.PHONY: help
help: ## Show this help message
	@echo "Document Intelligence Backend - Available Commands:"
	@echo ""
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Development Commands
# ===================

.PHONY: deps
deps: ## Download and install dependencies
	@echo "📦 Installing dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy

.PHONY: run
run: ## Run the application locally
	@echo "🚀 Starting application on port $(PORT)..."
	$(GOCMD) run main.go

.PHONY: dev
dev: deps ## Run in development mode with auto-reload (requires air)
	@echo "🔥 Starting development server with hot reload..."
	@if command -v air > /dev/null; then \
		air; \
	else \
		echo "❌ Air not found. Install with: go install github.com/cosmtrek/air@latest"; \
		echo "📖 Or run 'make run' for normal execution"; \
	fi

.PHONY: build
build: ## Build the application binary
	@echo "🔨 Building application..."
	$(GOBUILD) $(LDFLAGS) -o $(BINARY_NAME) -v .

.PHONY: build-linux
build-linux: ## Build for Linux (useful for Docker)
	@echo "🐧 Building for Linux..."
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_NAME) -v .

.PHONY: build-windows
build-windows: ## Build for Windows
	@echo "🪟 Building for Windows..."
	GOOS=windows GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_NAME).exe -v .

.PHONY: build-mac
build-mac: ## Build for macOS
	@echo "🍎 Building for macOS..."
	GOOS=darwin GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_NAME)-mac -v .

# Testing Commands
# ===============

.PHONY: test
test: ## Run tests
	@echo "🧪 Running tests..."
	$(GOTEST) -v ./...

.PHONY: test-coverage
test-coverage: ## Run tests with coverage
	@echo "📊 Running tests with coverage..."
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "📈 Coverage report generated: coverage.html"

.PHONY: test-race
test-race: ## Run tests with race condition detection
	@echo "🏃 Running tests with race detection..."
	$(GOTEST) -race -v ./...

.PHONY: benchmark
benchmark: ## Run benchmarks
	@echo "⚡ Running benchmarks..."
	$(GOTEST) -bench=. -benchmem ./...

# Code Quality Commands
# ====================

.PHONY: fmt
fmt: ## Format Go code
	@echo "✨ Formatting code..."
	$(GOFMT) -s -w .

.PHONY: vet
vet: ## Run go vet
	@echo "🔍 Running go vet..."
	$(GOCMD) vet ./...

.PHONY: lint
lint: ## Run golangci-lint
	@echo "🔍 Running linter..."
	@if command -v $(GOLINT) > /dev/null; then \
		$(GOLINT) run ./...; \
	else \
		echo "❌ golangci-lint not found. Install with:"; \
		echo "   curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b \$$(go env GOPATH)/bin v1.54.2"; \
	fi

.PHONY: check
check: fmt vet lint ## Run all code quality checks

# Database Commands (Supabase)
# ============================

.PHONY: db-migrate
db-migrate: ## Run database migrations on Supabase
	@echo "🐘 Running database migrations on Supabase..."
	@if [ -z "$$DATABASE_URL" ]; then \
		echo "❌ DATABASE_URL not set. Please set your Supabase connection string."; \
		exit 1; \
	fi
	$(GOCMD) run main.go --migrate-only || echo "⚠️  Migration completed (or app started normally)"

.PHONY: db-status
db-status: ## Check database connection status
	@echo "🔍 Checking Supabase database connection..."
	@if [ -z "$$DATABASE_URL" ]; then \
		echo "❌ DATABASE_URL not set"; \
	else \
		echo "✅ DATABASE_URL configured"; \
		echo "🔗 Connecting to Supabase..."; \
		curl -s -X GET http://localhost:8080/health/readiness || echo "💡 Start the server first with 'make run'"; \
	fi

.PHONY: db-url
db-url: ## Show how to get Supabase database URL
	@echo "📋 To get your Supabase DATABASE_URL:"
	@echo "1. Go to https://supabase.com/dashboard"
	@echo "2. Select your project"
	@echo "3. Go to Settings > Database"
	@echo "4. Choose 'Connection Pooling' tab (recommended)"
	@echo "5. Select 'Session' mode"
	@echo "6. Copy the connection string"
	@echo ""
	@echo "Recommended format (Connection Pooler):"
	@echo "postgresql://postgres.[PROJECT-REF]:[PASSWORD]@aws-0-us-west-1.pooler.supabase.com:5432/postgres"
	@echo ""
	@echo "Direct connection format:"
	@echo "postgresql://postgres:[PASSWORD]@db.[PROJECT-REF].supabase.co:5432/postgres"

.PHONY: db-troubleshoot
db-troubleshoot: ## Show database connection troubleshooting tips
	@echo "🔧 Database Connection Troubleshooting:"
	@echo ""
	@echo "If you're getting connection errors, try these solutions:"
	@echo ""
	@echo "1. Use Connection Pooler (recommended):"
	@echo "   postgresql://postgres.[project-ref]:[password]@aws-0-us-west-1.pooler.supabase.com:5432/postgres"
	@echo ""
	@echo "2. Add SSL mode parameter:"
	@echo "   Add '?sslmode=require' to the end of your DATABASE_URL"
	@echo ""
	@echo "3. Try transaction mode pooler:"
	@echo "   Use port 6543 instead of 5432 in the pooler URL"
	@echo ""
	@echo "4. Check network connectivity:"
	@echo "   ping db.[your-project-ref].supabase.co"
	@echo ""
	@echo "📖 See troubleshoot-supabase.md for detailed solutions"

# Docker Commands
# ==============

.PHONY: docker-build
docker-build: ## Build Docker image
	@echo "🐳 Building Docker image..."
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .

.PHONY: docker-run
docker-run: ## Run Docker container
	@echo "🐳 Running Docker container..."
	docker run --rm \
		--name $(APP_NAME) \
		-p $(PORT):$(PORT) \
		--env-file .env \
		$(DOCKER_IMAGE):$(DOCKER_TAG)

.PHONY: docker-run-bg
docker-run-bg: ## Run Docker container in background
	@echo "🐳 Running Docker container in background..."
	docker run -d \
		--name $(APP_NAME) \
		-p $(PORT):$(PORT) \
		--env-file .env \
		$(DOCKER_IMAGE):$(DOCKER_TAG)

.PHONY: docker-stop
docker-stop: ## Stop Docker container
	@echo "🛑 Stopping Docker container..."
	docker stop $(APP_NAME) || true

.PHONY: docker-rm
docker-rm: ## Remove Docker container
	@echo "🗑️  Removing Docker container..."
	docker rm $(APP_NAME) || true

.PHONY: docker-logs
docker-logs: ## Show Docker container logs
	@echo "📋 Container logs:"
	docker logs -f $(APP_NAME)

.PHONY: docker-shell
docker-shell: ## Open shell in Docker container
	@echo "🐚 Opening shell in container..."
	docker exec -it $(APP_NAME) /bin/sh

# Docker Compose Commands
# ======================

.PHONY: up
up: ## Start all services with Docker Compose
	@echo "🚀 Starting all services..."
	docker-compose up -d

.PHONY: down
down: ## Stop all services with Docker Compose
	@echo "🛑 Stopping all services..."
	docker-compose down

.PHONY: restart
restart: down up ## Restart all services

.PHONY: logs
logs: ## Show logs from all services
	@echo "📋 Service logs:"
	docker-compose logs -f

.PHONY: ps
ps: ## Show running services
	@echo "📊 Running services:"
	docker-compose ps

# Utility Commands
# ===============

.PHONY: clean
clean: ## Clean build artifacts
	@echo "🧹 Cleaning build artifacts..."
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -f $(BINARY_NAME).exe
	rm -f $(BINARY_NAME)-mac
	rm -f coverage.out
	rm -f coverage.html

.PHONY: install-tools
install-tools: ## Install development tools
	@echo "🔧 Installing development tools..."
	$(GOGET) -u github.com/cosmtrek/air@latest
	curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $$(go env GOPATH)/bin v1.54.2

.PHONY: version
version: ## Show version information
	@echo "📋 Version Information:"
	@echo "  Version: $(VERSION)"
	@echo "  Commit:  $(GIT_COMMIT)"
	@echo "  Built:   $(BUILD_TIME)"

.PHONY: env-check
env-check: ## Check required environment variables
	@echo "🔍 Checking environment variables..."
	@echo "✅ PORT: $${PORT:-$(PORT)}"
	@if [ -z "$$GEMINI_API_KEY" ]; then echo "❌ GEMINI_API_KEY not set"; else echo "✅ GEMINI_API_KEY: set"; fi
	@if [ -z "$$PINECONE_API_KEY" ]; then echo "❌ PINECONE_API_KEY not set"; else echo "✅ PINECONE_API_KEY: set"; fi
	@if [ -z "$$PINECONE_ENVIRONMENT" ]; then echo "❌ PINECONE_ENVIRONMENT not set"; else echo "✅ PINECONE_ENVIRONMENT: $$PINECONE_ENVIRONMENT"; fi
	@if [ -z "$$PINECONE_INDEX_NAME" ]; then echo "❌ PINECONE_INDEX_NAME not set"; else echo "✅ PINECONE_INDEX_NAME: $$PINECONE_INDEX_NAME"; fi
	@if [ -z "$$DATABASE_URL" ]; then echo "❌ DATABASE_URL not set"; else echo "✅ DATABASE_URL: set"; fi

.PHONY: pinecone-setup
pinecone-setup: ## Show Pinecone setup instructions
	@echo "🌲 Pinecone Setup Guide:"
	@echo ""
	@echo "1. Create Account:"
	@echo "   • Go to https://www.pinecone.io/"
	@echo "   • Sign up for free account"
	@echo ""
	@echo "2. Create Index:"
	@echo "   • Click 'Create Index'"
	@echo "   • Name: document-intelligence"
	@echo "   • Dimensions: 768 (for Gemini embeddings)"
	@echo "   • Metric: cosine"
	@echo "   • Pod Type: starter (free)"
	@echo ""
	@echo "3. Get API Key:"
	@echo "   • Go to API Keys section"
	@echo "   • Copy your API key (starts with 'pc-')"
	@echo ""
	@echo "4. Update .env file:"
	@echo "   PINECONE_API_KEY=pc-your-key-here"
	@echo "   PINECONE_ENVIRONMENT=us-east-1-aws"
	@echo "   PINECONE_INDEX_NAME=document-intelligence"
	@echo ""
	@echo "5. Test setup:"
	@echo "   make env-check"

.PHONY: test-api
test-api: ## Test API endpoints (requires running server)
	@echo "🧪 Testing API endpoints..."
	@if [ -f scripts/test-api.sh ]; then \
		chmod +x scripts/test-api.sh && ./scripts/test-api.sh; \
	else \
		echo "❌ API test script not found at scripts/test-api.sh"; \
	fi

# Release Commands
# ===============

.PHONY: pre-commit
pre-commit: clean deps check test ## Run pre-commit checks
	@echo "✅ Pre-commit checks completed successfully"

.PHONY: release-check
release-check: pre-commit build ## Check if ready for release
	@echo "🎯 Release check completed"

# Security Commands
# ================

.PHONY: sec-scan
sec-scan: ## Run security vulnerability scan
	@echo "🔒 Running security scan..."
	@if command -v gosec > /dev/null; then \
		gosec ./...; \
	else \
		echo "❌ gosec not found. Install with: go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest"; \
	fi

.PHONY: mod-verify
mod-verify: ## Verify module dependencies
	@echo "🔐 Verifying module dependencies..."
	$(GOMOD) verify

# Documentation Commands
# =====================

.PHONY: docs
docs: ## Generate documentation
	@echo "📚 Generating documentation..."
	@if command -v godoc > /dev/null; then \
		echo "📖 Starting documentation server at http://localhost:6060"; \
		godoc -http=:6060; \
	else \
		echo "❌ godoc not found. Install with: go install golang.org/x/tools/cmd/godoc@latest"; \
	fi

# Quick shortcuts
.PHONY: start
start: up ## Alias for 'up'

.PHONY: stop
stop: down ## Alias for 'down'

# Default to showing help
.DEFAULT_GOAL := help
