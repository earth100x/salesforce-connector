.PHONY: build clean test run help install-deps

# Binary name
BINARY_NAME=salesforce-connector

# Build the application
build:
	@echo "🔨 Building $(BINARY_NAME)..."
	go build -o bin/$(BINARY_NAME) ./cmd
	@echo "✅ Build complete! Binary: bin/$(BINARY_NAME)"

# Install dependencies
install-deps:
	@echo "📦 Installing dependencies..."
	go mod tidy
	go mod download
	@echo "✅ Dependencies installed"

# Run the application
run: build
	@echo "🚀 Running $(BINARY_NAME)..."
	./bin/$(BINARY_NAME)

# Run tests
test:
	@echo "🧪 Running tests..."
	go test -v ./...
	@echo "✅ Tests complete"

# Clean build artifacts
clean:
	@echo "🧹 Cleaning build artifacts..."
	rm -rf bin/
	go clean
	@echo "✅ Clean complete"

# Show help
help:
	@echo "Available commands:"
	@echo "  build        - Build the application"
	@echo "  install-deps - Install Go dependencies"
	@echo "  run         - Build and run the application"
	@echo "  test        - Run tests"
	@echo "  clean       - Clean build artifacts"
	@echo "  help        - Show this help message"
	@echo ""
	@echo "Usage examples:"
	@echo "  make build"
	@echo "  make run"
	@echo "  ./bin/$(BINARY_NAME) create-case -s 'Test Case'"
	@echo "  ./bin/$(BINARY_NAME) test-connection"
	@echo "  ./bin/$(BINARY_NAME) query 'SELECT Id, Name FROM Account LIMIT 5'"

# Default target
all: install-deps build test
