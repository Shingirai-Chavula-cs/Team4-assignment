.PHONY: help format build build-client build-master build-node clean run-master run-node run-client

# Variables
BACKEND_DIR := backend
BUILD_DIR := bin
CLIENT_OUTPUT := $(BUILD_DIR)/client-cli
MASTER_OUTPUT := $(BUILD_DIR)/master
NODE_OUTPUT := $(BUILD_DIR)/node

# Go build variables
GO := go
GOFMT := gofmt
GOFMT_FLAGS := -w -s

help:
	@echo "Distributed File System - Build and Format Helper"
	@echo ""
	@echo "Available targets:"
	@echo "  make format        Format all Go code"
	@echo "  make build         Build all executables (client, master, node)"
	@echo "  make build-client  Build client executable only"
	@echo "  make build-master  Build master executable only"
	@echo "  make build-node    Build node executable only"
	@echo "  make clean         Remove built executables"
	@echo "  make run-master    Run master server"
	@echo "  make run-node      Run node server"
	@echo "  make run-client    Run client (requires ARGS like 'upload file.txt')"
	@echo "  make help          Show this help message"

# Format all Go files
format:
	@echo "Formatting Go code..."
	@cd $(BACKEND_DIR) && $(GO) fmt ./...
	@echo "✓ Formatting complete"

# Build all executables
build: build-client build-master build-node
	@echo "✓ All executables built"

# Build client
build-client:
	@echo "Building client-cli..."
	@mkdir -p $(BUILD_DIR)
	@cd $(BACKEND_DIR) && $(GO) build -o ../$(CLIENT_OUTPUT) ./cmd/client-cli
	@echo "✓ Client built: $(CLIENT_OUTPUT)"

# Build master
build-master:
	@echo "Building master..."
	@mkdir -p $(BUILD_DIR)
	@cd $(BACKEND_DIR) && $(GO) build -o ../$(MASTER_OUTPUT) ./cmd/master
	@echo "✓ Master built: $(MASTER_OUTPUT)"

# Build node
build-node:
	@echo "Building node..."
	@mkdir -p $(BUILD_DIR)
	@cd $(BACKEND_DIR) && $(GO) build -o ../$(NODE_OUTPUT) ./cmd/node
	@echo "✓ Node built: $(NODE_OUTPUT)"

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf $(BUILD_DIR)
	@echo "✓ Cleanup complete"

# Run targets
run-master: build-master
	@echo "Running master server..."
	@./$(MASTER_OUTPUT)

run-node: build-node
	@echo "Running node server..."
	@./$(NODE_OUTPUT)

run-client: build-client
	@echo "Running client..."
	@./$(CLIENT_OUTPUT) $(ARGS)
