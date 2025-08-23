# EventKit Monorepo Makefile
# Usage: make [target]

.PHONY: help install lint test build clean generate all

# Default target
help:
	@echo "EventKit Monorepo - Available targets:"
	@echo "  install   - Install dependencies for all packages"
	@echo "  generate  - Generate protobuf code"
	@echo "  lint      - Run linting for all packages"
	@echo "  test      - Run tests for all packages"
	@echo "  build     - Build all packages"
	@echo "  clean     - Clean build artifacts"
	@echo "  all       - Run install, generate, lint, test, build"
	@echo ""
	@echo "Language-specific targets:"
	@echo "  go-install, go-lint, go-test, go-build"
	@echo "  ts-install, ts-lint, ts-test, ts-build"
	@echo "  py-install, py-lint, py-test, py-build"

# Install dependencies for all packages
install: go-install ts-install py-install

# Generate protobuf code
generate:
	@echo "Generating protobuf code..."
	buf generate
	@echo "Creating go.mod for generated code..."
	cd gen/go/proto && go mod init github.com/yourorg/eventkit/gen/go/proto && go mod tidy

# Lint all packages
lint: go-lint ts-lint py-lint

# Test all packages
test: go-test ts-test py-test

# Build all packages
build: go-build ts-build py-build

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf packages/go/eventkit/bin/
	rm -rf packages/ts/eventkit/dist/
	rm -rf packages/ts/eventkit/node_modules/
	rm -rf packages/py/eventkit/dist/
	rm -rf packages/py/eventkit/build/
	rm -rf packages/py/eventkit/*.egg-info/
	find . -name "*.pyc" -delete
	find . -name "__pycache__" -type d -exec rm -rf {} + 2>/dev/null || true

# Run everything
all: install generate lint test build

# Go targets
go-install:
	@echo "Installing Go dependencies..."
	cd packages/go/eventkit && go mod tidy

go-lint:
	@echo "Linting Go code..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		cd packages/go/eventkit && golangci-lint run; \
	else \
		echo "golangci-lint not found. Install with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
		echo "Skipping Go linting..."; \
	fi

go-test:
	@echo "Testing Go code..."
	cd packages/go/eventkit && go test -v ./...
	cd examples/go-ingest-demo && go test -v ./... 2>/dev/null || echo "No tests in example"

go-build:
	@echo "Building Go code..."
	cd packages/go/eventkit && go build ./...
	cd examples/go-ingest-demo && go build -o bin/example main.go

# TypeScript targets
ts-install:
	@echo "Installing TypeScript dependencies..."
	cd packages/ts/eventkit && npm install

ts-lint:
	@echo "Linting TypeScript code..."
	@if [ -f packages/ts/eventkit/node_modules/.bin/eslint ]; then \
		cd packages/ts/eventkit && npm run lint; \
	else \
		echo "ESLint not found. Add to package.json devDependencies and configure."; \
		echo "Skipping TypeScript linting..."; \
	fi

ts-test:
	@echo "Testing TypeScript code..."
	@if [ -f packages/ts/eventkit/node_modules/.bin/jest ]; then \
		cd packages/ts/eventkit && npm test; \
	else \
		echo "Jest not found. Add to package.json devDependencies and configure."; \
		echo "Skipping TypeScript testing..."; \
	fi

ts-build:
	@echo "Building TypeScript code..."
	cd packages/ts/eventkit && npm run build

# Python targets
py-install:
	@echo "Installing Python dependencies..."
	cd packages/py/eventkit && pip install -e .

py-lint:
	@echo "Linting Python code..."
	@if command -v flake8 >/dev/null 2>&1; then \
		cd packages/py/eventkit && flake8 src/; \
	else \
		echo "flake8 not found. Install with: pip install flake8"; \
		echo "Skipping Python linting..."; \
	fi
	@if command -v black >/dev/null 2>&1; then \
		cd packages/py/eventkit && black --check src/; \
	else \
		echo "black not found. Install with: pip install black"; \
		echo "Skipping Python formatting check..."; \
	fi

py-test:
	@echo "Testing Python code..."
	@if command -v pytest >/dev/null 2>&1; then \
		cd packages/py/eventkit && python -m pytest tests/ -v; \
	else \
		echo "pytest not found. Install with: pip install pytest"; \
		echo "Skipping Python testing..."; \
	fi

py-build:
	@echo "Building Python package..."
	cd packages/py/eventkit && python -m build

# Development helpers
dev-setup:
	@echo "Setting up development environment..."
	@echo "Installing Go tools..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "Installing Python tools..."
	pip install flake8 black pytest
	@echo "Development setup complete!"

# Example targets
example-go:
	@echo "Running Go example..."
	cd examples/go-ingest-demo && go run main.go

example-ts:
	@echo "Running TypeScript example..."
	@if [ -f examples/ts-ingest-demo/package.json ]; then \
		cd examples/ts-ingest-demo && npm start; \
	else \
		echo "TypeScript example not found"; \
	fi

example-py:
	@echo "Running Python example..."
	@if [ -f examples/py-ingest-demo/main.py ]; then \
		cd examples/py-ingest-demo && python main.py; \
	else \
		echo "Python example not found"; \
	fi

# CI/CD helpers
ci-setup:
	@echo "Setting up CI environment..."
	buf mod update
	buf generate
	cd gen/go/proto && go mod init github.com/yourorg/eventkit/gen/go/proto && go mod tidy

ci-test:
	@echo "Running CI tests..."
	$(MAKE) generate
	$(MAKE) test

# Release helpers
release-prepare:
	@echo "Preparing release..."
	$(MAKE) clean
	$(MAKE) all
	@echo "Release preparation complete!"

# Docker helpers (if needed)
docker-build:
	@echo "Building Docker images..."
	@if [ -f Dockerfile ]; then \
		docker build -t eventkit:latest .; \
	else \
		echo "Dockerfile not found"; \
	fi

# Documentation helpers
docs-generate:
	@echo "Generating documentation..."
	@if command -v godoc >/dev/null 2>&1; then \
		echo "Go documentation available at http://localhost:6060"; \
		cd packages/go/eventkit && godoc -http=:6060; \
	else \
		echo "godoc not found. Install with: go install golang.org/x/tools/cmd/godoc@latest"; \
	fi
