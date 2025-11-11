.PHONY: build clean install test run help

BINARY_NAME=libvirt-vm-manager
GO=go
INSTALL_PATH=/usr/local/bin

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the binary
	$(GO) build -o $(BINARY_NAME) .

clean: ## Clean build artifacts
	$(GO) clean
	rm -f $(BINARY_NAME)

install: build ## Install the binary to system path
	sudo cp $(BINARY_NAME) $(INSTALL_PATH)/

test: ## Run tests
	$(GO) test -v ./...

run: build ## Build and run with example config
	./$(BINARY_NAME) -action list

deps: ## Download dependencies
	$(GO) mod download
	$(GO) mod tidy

fmt: ## Format code
	$(GO) fmt ./...

vet: ## Run go vet
	$(GO) vet ./...

all: deps fmt vet build ## Run deps, fmt, vet, and build
