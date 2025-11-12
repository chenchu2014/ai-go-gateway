SHELL := /bin/bash
ROOT := $(CURDIR)
GOCACHE ?= $(ROOT)/.gocache
BINARY_NAME := gateway
BUILD_DIR := bin

.PHONY: tools.install lint test buf.generate build run clean help

tools.install: ## Install required tooling (golangci-lint, buf, k6)
	@echo "Installing required tooling (golangci-lint, buf, k6)..."
	GOCACHE=$(GOCACHE) go install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.59.1
	GOCACHE=$(GOCACHE) go install github.com/bufbuild/buf/cmd/buf@v1.35.0
	GOCACHE=$(GOCACHE) go install go.k6.io/k6@v0.49.0
	@echo "✅ Tools installed"

lint: ## Run linters
	@echo "Running golangci-lint..."
	GOCACHE=$(GOCACHE) golangci-lint run ./...
	@echo "✅ Lint passed"

test: ## Run all tests
	@echo "Running tests..."
	GOCACHE=$(GOCACHE) go test ./... -short
	@echo "✅ Tests completed"

test-verbose: ## Run tests with verbose output
	@echo "Running tests (verbose)..."
	GOCACHE=$(GOCACHE) go test ./... -short -v

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	GOCACHE=$(GOCACHE) go test ./... -short -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "✅ Coverage report generated: coverage.html"

buf.generate: ## Generate code from proto files
	@echo "Generating gRPC code from proto files..."
	@export PATH="$$HOME/go/bin:$$PATH" && buf generate
	@echo "✅ Proto generation complete"

build: ## Build the gateway binary
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/gateway
	@echo "✅ Binary built: $(BUILD_DIR)/$(BINARY_NAME)"

run: ## Run the gateway in development mode
	@./start-dev.sh

run-binary: build ## Build and run the binary
	@echo "Running $(BINARY_NAME)..."
	@$(BUILD_DIR)/$(BINARY_NAME)

clean: ## Clean build artifacts
	@echo "Cleaning build artifacts..."
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html
	@echo "✅ Cleaned"

tidy: ## Run go mod tidy
	@echo "Running go mod tidy..."
	go mod tidy
	@echo "✅ Dependencies tidied"

docker-observability: ## Start observability stack
	@echo "Starting observability stack..."
	cd deploy/observability && docker-compose up -d
	@echo "✅ Observability stack started"
	@echo "   Grafana:    http://localhost:3000 (admin/admin)"
	@echo "   Prometheus: http://localhost:9090"

docker-stop: ## Stop observability stack
	@echo "Stopping observability stack..."
	cd deploy/observability && docker-compose down
	@echo "✅ Observability stack stopped"

dev-setup: tools.install tidy docker-observability ## Complete development setup
	@echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
	@echo "✅ Development environment ready!"
	@echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
	@echo ""
	@echo "Next steps:"
	@echo "  1. Set environment variables (see README.md)"
	@echo "  2. Run: make run"
	@echo ""

all: tidy lint test build ## Run tidy, lint, test, and build

.PHONY: help
help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)
