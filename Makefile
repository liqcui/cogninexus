.PHONY: help build test clean install-deps deploy-infra deploy

help: ## Display this help message
	@echo "CogniNexus - Makefile Commands"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# Go build variables
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOCLEAN=$(GOCMD) clean
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Binary names - Active services only (deprecated services moved to cmd/_archive/)
# Consolidated services: platform-service, observability-service, api-server, ai-service (NEW)
# Core services: gpu-resource-service, workflow-service, job-manager-service, scheduler-service, billing-service
# Infrastructure: api-gateway, service-registry, audit-service, image-service
SERVICES=platform-service observability-service api-server ai-service \
         gpu-resource-service workflow-service job-manager-service \
         scheduler-service billing-service audit-service image-service \
         api-gateway service-registry

# Build all services
build: ## Build all services
	@echo "Building all services..."
	@for service in $(SERVICES); do \
		echo "Building $$service..."; \
		$(GOBUILD) -o bin/$$service ./cmd/$$service; \
	done

# Build specific service
build-%: ## Build specific service (e.g., make build-auth-service)
	@echo "Building $*..."
	$(GOBUILD) -o bin/$* ./cmd/$*

# Run tests
test: ## Run all tests
	$(GOTEST) -v -race -coverprofile=coverage.out ./...

# Run tests with coverage
test-coverage: test ## Run tests with coverage report
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Clean build artifacts
clean: ## Clean build artifacts
	$(GOCLEAN)
	rm -rf bin/
	rm -f coverage.out coverage.html

# Install Go dependencies
install-deps: ## Install Go dependencies
	@echo "Installing Go dependencies..."
	$(GOGET) -u ./...
	$(GOMOD) tidy
	$(GOMOD) download

# Lint code
lint: ## Run golangci-lint
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	golangci-lint run --timeout=5m

# Format code
fmt: ## Format Go code
	@echo "Formatting code..."
	$(GOCMD) fmt ./...
	@which goimports > /dev/null || go install golang.org/x/tools/cmd/goimports@latest
	goimports -w .

# Generate code (proto, mocks, etc.)
generate: ## Generate code from proto files
	@echo "Generating code..."
	@which protoc > /dev/null || (echo "protoc not found. Please install Protocol Buffers compiler." && exit 1)
	protoc --go_out=. --go-grpc_out=. api/proto/**/*.proto

# Database migrations
migrate-up: ## Run database migrations up
	@echo "Running database migrations..."
	@which migrate > /dev/null || go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	migrate -path migrations -database "$(DB_URL)" up

migrate-down: ## Rollback database migrations
	@echo "Rolling back database migrations..."
	migrate -path migrations -database "$(DB_URL)" down 1

migrate-create: ## Create new migration (usage: make migrate-create NAME=add_users_table)
	@echo "Creating migration: $(NAME)"
	migrate create -ext sql -dir migrations -seq $(NAME)

# Docker
docker-build: ## Build Docker images for all services
	@echo "Building Docker images..."
	@for service in $(SERVICES); do \
		echo "Building Docker image for $$service..."; \
		docker build -f deployments/docker/Dockerfile.$$service -t gpukubeai/$$service:latest .; \
	done

docker-push: ## Push Docker images
	@echo "Pushing Docker images..."
	@for service in $(SERVICES); do \
		docker push gpukubeai/$$service:latest; \
	done

# Kubernetes deployment
deploy-infra: ## Deploy infrastructure components (PostgreSQL, Redis, etc.)
	@echo "Deploying infrastructure..."
	kubectl apply -k deployments/kubernetes/base/infrastructure

deploy: ## Deploy GPUkubeAI services
	@echo "Deploying GPUkubeAI services..."
	kubectl apply -k deployments/kubernetes/overlays/dev

undeploy: ## Remove GPUkubeAI deployment
	@echo "Removing GPUkubeAI deployment..."
	kubectl delete -k deployments/kubernetes/overlays/dev

# Development
dev-setup: ## Setup development environment
	@echo "Setting up development environment..."
	@which kind > /dev/null || (echo "Installing kind..." && go install sigs.k8s.io/kind@latest)
	@which kubectl > /dev/null || (echo "Please install kubectl" && exit 1)
	@which helm > /dev/null || (echo "Please install helm" && exit 1)
	kind create cluster --name gpukubeai --config scripts/kind-config.yaml || true
	kubectl cluster-info --context kind-gpukubeai

dev-clean: ## Clean development environment
	kind delete cluster --name gpukubeai

# Frontend
web-install: ## Install frontend dependencies
	cd web && npm install

web-dev: ## Run frontend development server
	cd web && npm run dev

web-build: ## Build frontend for production
	cd web && npm run build

# Complete setup
setup: install-deps dev-setup deploy-infra ## Complete setup (deps + dev cluster + infrastructure)
	@echo "Setup complete! Run 'make deploy' to deploy services."

# Run locally (for development)
run-%: ## Run specific service locally (e.g., make run-auth-service)
	@echo "Running $* locally..."
	$(GOCMD) run ./cmd/$*/main.go
