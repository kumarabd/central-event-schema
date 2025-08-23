# Central Event Schema CI/CD Setup

This document describes the CI/CD setup for the Central Event Schema monorepo, including GitHub Actions workflows and local development tools.

## GitHub Actions Workflows

### 1. CI Workflow (`.github/workflows/ci.yml`)
Runs on every push to main and pull requests:
- Generates protobuf code using buf
- Builds and tests Go, TypeScript, and Python packages
- Ensures all packages compile and pass basic tests

### 2. Release Draft Workflow (`.github/workflows/release-draft.yml`)
Creates draft releases when tags are pushed:
- Triggers on `v*.*.*` tags
- Creates draft GitHub releases automatically

### 3. Publishing Workflows

#### Go Package Publishing (`.github/workflows/publish-go.yml`)
- Publishes to Go module proxy
- Requires `GOPROXY_TOKEN` secret
- Builds and tests before publishing

#### TypeScript Package Publishing (`.github/workflows/publish-ts.yml`)
- Publishes to GitHub Packages (npm registry)
- Uses `GITHUB_TOKEN` for authentication
- Builds and tests before publishing

#### Python Package Publishing (`.github/workflows/publish-py.yml`)
- Publishes to PyPI
- Requires `PYPI_API_TOKEN` secret
- Builds and tests before publishing

## Required Secrets

Add these secrets to your GitHub repository:

```bash
# For Go module proxy publishing
GOPROXY_TOKEN=your_go_proxy_token

# For PyPI publishing
PYPI_API_TOKEN=your_pypi_api_token

# For GitHub Packages (automatically available)
GITHUB_TOKEN=auto_provided
```

## Makefile Commands

The project includes a comprehensive Makefile for local development and CI operations.

### Basic Commands
```bash
make help          # Show all available commands
make install       # Install dependencies for all packages
make generate      # Generate protobuf code
make lint          # Run linting for all packages
make test          # Run tests for all packages
make build         # Build all packages
make clean         # Clean build artifacts
make all           # Run install, generate, lint, test, build
```

### Language-Specific Commands
```bash
# Go
make go-install    # Install Go dependencies
make go-lint       # Run Go linting (requires golangci-lint)
make go-test       # Run Go tests
make go-build      # Build Go packages

# TypeScript
make ts-install    # Install TypeScript dependencies
make ts-lint       # Run TypeScript linting (requires ESLint)
make ts-test       # Run TypeScript tests (requires Jest)
make ts-build      # Build TypeScript packages

# Python
make py-install    # Install Python dependencies
make py-lint       # Run Python linting (requires flake8, black)
make py-test       # Run Python tests (requires pytest)
make py-build      # Build Python packages
```

### Development Helpers
```bash
make dev-setup     # Install development tools
make example-go    # Run Go example
make example-ts    # Run TypeScript example
make example-py    # Run Python example
```

### CI/CD Helpers
```bash
make ci-setup      # Setup CI environment
make ci-test       # Run CI tests
make release-prepare # Prepare for release
```

## Development Setup

### Prerequisites
- Go 1.25+
- Node.js 20+
- Python 3.9+
- buf CLI

### Initial Setup
```bash
# Clone the repository
git clone https://github.com/yourorg/eventkit.git
cd eventkit

# Install development tools
make dev-setup

# Install dependencies and generate code
make install
make generate

# Run tests to verify setup
make test
```

## Testing

### Running Tests
```bash
# Run all tests
make test

# Run language-specific tests
make go-test
make ts-test
make py-test
```

### Test Coverage
- Go: Built-in coverage with `go test -cover`
- TypeScript: Jest coverage reports
- Python: pytest coverage (configure in pyproject.toml)

## Linting

### Running Linters
```bash
# Run all linters
make lint

# Run language-specific linters
make go-lint
make ts-lint
make py-lint
```

### Linting Tools
- **Go**: golangci-lint
- **TypeScript**: ESLint with TypeScript support
- **Python**: flake8, black

## Building

### Building Packages
```bash
# Build all packages
make build

# Build language-specific packages
make go-build
make ts-build
make py-build
```

### Build Artifacts
- **Go**: Compiled binaries in `packages/go/eventkit/bin/`
- **TypeScript**: Compiled JS in `packages/ts/eventkit/dist/`
- **Python**: Wheel and source distributions in `packages/py/eventkit/dist/`

## Publishing

### Manual Publishing
```bash
# Prepare for release
make release-prepare

# Create and push a tag
git tag v1.0.0
git push origin v1.0.0
```

### Automated Publishing
Publishing workflows automatically trigger when tags are pushed:
- `v1.0.0` → Triggers all publishing workflows
- Workflows run in parallel for each language
- Each workflow builds, tests, and publishes independently

## Troubleshooting

### Common Issues

1. **buf not found**: Install buf CLI
   ```bash
   brew install bufbuild/buf/buf
   ```

2. **Go module issues**: Ensure go.mod files are properly configured
   ```bash
   make go-install
   ```

3. **TypeScript build errors**: Check dependencies and configuration
   ```bash
   make ts-install
   make ts-build
   ```

4. **Python import errors**: Ensure package is installed in development mode
   ```bash
   make py-install
   ```

### CI/CD Debugging
- Check workflow logs in GitHub Actions
- Verify secrets are properly configured
- Ensure all dependencies are specified in package files

## Configuration Files

### Go
- `packages/go/eventkit/go.mod` - Module dependencies
- `packages/go/eventkit/go.sum` - Dependency checksums

### TypeScript
- `packages/ts/eventkit/package.json` - Dependencies and scripts
- `packages/ts/eventkit/tsconfig.json` - TypeScript configuration
- `packages/ts/eventkit/.eslintrc.js` - ESLint configuration
- `packages/ts/eventkit/jest.config.js` - Jest configuration

### Python
- `packages/py/eventkit/pyproject.toml` - Package configuration
- `packages/py/eventkit/.flake8` - flake8 configuration

### Protobuf
- `buf.yaml` - buf configuration
- `buf.gen.yaml` - Code generation configuration
- `proto/eventkit/v1/eventkit.proto` - Protocol buffer definitions
