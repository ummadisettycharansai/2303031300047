.PHONY: help build run test clean fmt lint install-deps

# Default target
help:
	@echo "Affordmed Backend API - Makefile"
	@echo ""
	@echo "Available targets:"
	@echo "  make build       - Build the application"
	@echo "  make run         - Run the application"
	@echo "  make test        - Run tests (basic)"
	@echo "  make fmt         - Format Go code"
	@echo "  make clean       - Clean build artifacts"
	@echo "  make install-deps - Download dependencies"
	@echo "  make tidy        - Tidy go.mod"
	@echo "  make vet         - Run go vet"
	@echo "  make all         - Format, tidy, build"

# Install dependencies
install-deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Tidy modules
tidy:
	@echo "Tidying go.mod..."
	go mod tidy

# Vet code
vet:
	@echo "Running go vet..."
	go vet ./...

# Build the application
build:
	@echo "Building application..."
	go build -o affordmed-backend.exe .

# Run the application
run:
	@echo "Running application..."
	go run .

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	del /f /s *.exe 2>nul
	del /f /s *.test 2>nul
	rmdir /s /q bin 2>nul
	rmdir /s /q logs 2>nul
	@echo "Cleaned successfully"

# Run basic tests
test:
	@echo "Running tests..."
	go test -v ./...

# All checks before commit
all: fmt tidy vet build
	@echo "All checks passed!"
	@echo "Ready to commit"

.DEFAULT_GOAL := help
