.PHONY: help build run test clean deps migrate

# Default target
help:
	@echo "Available commands:"
	@echo "  build    - Build the application"
	@echo "  run      - Run the application"
	@echo "  test     - Run tests"
	@echo "  clean    - Clean build artifacts"
	@echo "  deps     - Download dependencies"
	@echo "  migrate  - Run database migrations"

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	go mod download

# Build the application
build: deps
	@echo "Building application..."
	go build -o bin/api cmd/api/main.go

# Run the application
run: deps
	@echo "Running application..."
	go run cmd/api/main.go

# Run tests
test: deps
	@echo "Running tests..."
	go test ./...

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	go clean

# Run database migrations
migrate: deps
	@echo "Running database migrations..."
	go run cmd/api/main.go --migrate-only

# Install dependencies (for development)
install: deps
	@echo "Installing development tools..."
	go install github.com/cosmtrek/air@latest

# Run with hot reload (requires air)
dev: install
	@echo "Starting development server with hot reload..."
	air
