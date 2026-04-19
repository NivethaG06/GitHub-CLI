# Makefile for GitHub CLI Automation Tool

# Variables
BINARY_NAME=github-setup
GO_FILES=main.go
INSTALL_PATH=/usr/local/bin

# Default target
.PHONY: all
all: build

# Build the application
.PHONY: build
build:
	@echo "🔨 Building $(BINARY_NAME)..."
	@go build -o $(BINARY_NAME) $(GO_FILES)
	@echo "✅ Build complete: ./$(BINARY_NAME)"

# Run the application
.PHONY: run
run:
	@echo "🚀 Running $(BINARY_NAME)..."
	@go run $(GO_FILES)

# Install the binary globally
.PHONY: install
install: build
	@echo "📦 Installing $(BINARY_NAME) to $(INSTALL_PATH)..."
	@sudo mv $(BINARY_NAME) $(INSTALL_PATH)/
	@echo "✅ Installed successfully. You can now run '$(BINARY_NAME)' from anywhere."

# Uninstall the binary
.PHONY: uninstall
uninstall:
	@echo "🗑️  Uninstalling $(BINARY_NAME)..."
	@sudo rm -f $(INSTALL_PATH)/$(BINARY_NAME)
	@echo "✅ Uninstalled successfully."

# Clean build artifacts
.PHONY: clean
clean:
	@echo "🧹 Cleaning build artifacts..."
	@rm -f $(BINARY_NAME)
	@echo "✅ Clean complete."

# Format Go code
.PHONY: fmt
fmt:
	@echo "📝 Formatting Go code..."
	@go fmt $(GO_FILES)
	@echo "✅ Format complete."

# Run Go vet
.PHONY: vet
vet:
	@echo "🔍 Running go vet..."
	@go vet $(GO_FILES)
	@echo "✅ Vet complete."

# Check prerequisites
.PHONY: check
check:
	@echo "🔍 Checking prerequisites..."
	@command -v git >/dev/null 2>&1 || { echo "❌ Git is not installed. Run: brew install git"; exit 1; }
	@command -v go >/dev/null 2>&1 || { echo "❌ Go is not installed. Run: brew install go"; exit 1; }
	@command -v gh >/dev/null 2>&1 || { echo "❌ GitHub CLI is not installed. Run: brew install gh"; exit 1; }
	@echo "✅ All prerequisites are installed."
	@echo ""
	@echo "Git version: $$(git --version)"
	@echo "Go version: $$(go version)"
	@echo "GitHub CLI version: $$(gh --version | head -n 1)"

# Help target
.PHONY: help
help:
	@echo "GitHub CLI Automation Tool - Makefile Commands"
	@echo "================================================"
	@echo ""
	@echo "Available targets:"
	@echo "  make build      - Build the application"
	@echo "  make run        - Run the application without building"
	@echo "  make install    - Build and install globally to $(INSTALL_PATH)"
	@echo "  make uninstall  - Remove the installed binary"
	@echo "  make clean      - Remove build artifacts"
	@echo "  make fmt        - Format Go code"
	@echo "  make vet        - Run go vet for code analysis"
	@echo "  make check      - Check if all prerequisites are installed"
	@echo "  make help       - Show this help message"
	@echo ""
	@echo "Examples:"
	@echo "  make build && ./$(BINARY_NAME)  - Build and run locally"
	@echo "  make install                     - Install for system-wide use"
	@echo "  make check                       - Verify prerequisites"