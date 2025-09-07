# SMTP Gateway Makefile

.PHONY: build test test-cover clean run run-prod install lint vet fmt

# Build the application
build:
	go build -o smtp-gateway.exe ./cmd/smtp-gateway

# Build for production (with optimizations)
build-prod:
	CGO_ENABLED=0 go build -ldflags="-w -s" -o smtp-gateway.exe ./cmd/smtp-gateway

# Run tests
test:
	go test ./...

# Run tests with coverage
test-cover:
	go test ./... -cover

# Run tests with detailed coverage report
test-coverage-report:
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated at coverage.html"

# Clean build artifacts
clean:
	rm -f smtp-gateway.exe
	rm -f coverage.out
	rm -f coverage.html

# Run with development config
run:
	go run ./cmd/smtp-gateway -config config.json

# Run with production config
run-prod:
	go run ./cmd/smtp-gateway -config config-production.json

# Install dependencies
install:
	go mod download
	go mod tidy

# Lint the code
lint:
	golangci-lint run

# Vet the code
vet:
	go vet ./...

# Format the code
fmt:
	go fmt ./...

# Check everything
check: vet fmt test-cover

# Help
help:
	@echo "Available targets:"
	@echo "  build                 - Build the application"
	@echo "  build-prod           - Build for production with optimizations"
	@echo "  test                 - Run tests"
	@echo "  test-cover           - Run tests with coverage"
	@echo "  test-coverage-report - Generate HTML coverage report"
	@echo "  clean                - Clean build artifacts"
	@echo "  run                  - Run with development config"
	@echo "  run-prod             - Run with production config"
	@echo "  install              - Install dependencies"
	@echo "  lint                 - Lint the code"
	@echo "  vet                  - Vet the code"
	@echo "  fmt                  - Format the code"
	@echo "  check                - Run vet, fmt, and test-cover"
	@echo "  help                 - Show this help"
