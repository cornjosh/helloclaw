.PHONY: build clean test lint run install

# Binary names
BINARY := helloclaw
GATEWAY := gateway

# Go parameters
GOCMD := go
GOBUILD := $(GOCMD) build
GOCLEAN := $(GOCMD) clean
GOTEST := $(GOCMD) test
GOGET := $(GOCMD) get
GOMOD := $(GOCMD) mod

# Build flags
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -ldflags "-X main.Version=$(VERSION)"

# Main targets
build: ## Build the main binary
	$(GOBUILD) $(LDFLAGS) -o $(BINARY) ./cmd/helloclaw

build-gateway: ## Build the gateway binary
	$(GOBUILD) $(LDFLAGS) -o $(GATEWAY) ./cmd/gateway

build-all: build build-gateway ## Build all binaries

clean: ## Clean build artifacts
	$(GOCLEAN)
	rm -f $(BINARY) $(GATEWAY)

test: ## Run tests
	$(GOTEST) -v ./...

test-coverage: ## Run tests with coverage
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

lint: ## Run linter
	@which golangci-lint > /dev/null || go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	golangci-lint run ./...

run: build ## Build and run
	./$(BINARY)

install: build ## Install binary to GOPATH/bin
	cp $(BINARY) $(GOPATH)/bin/

deps: ## Download dependencies
	$(GOMOD) download
	$(GOMOD) tidy

# Development
dev: ## Run in development mode with hot reload
	@which air > /dev/null || go install github.com/cosmtrek/air@latest
	air

# Help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-16s\033[0m %s\n", $$1, $$2}'
