# Contributing to dubbl-go

Thank you for your interest in contributing to dubbl-go! This document provides guidelines and instructions for contributing.

## Getting Started

1. Fork the repository
2. Clone your fork:
   ```bash
   git clone https://github.com/YOUR_USERNAME/dubbl-go.git
   cd dubbl-go
   ```
3. Create a feature branch:
   ```bash
   git checkout -b feature/your-feature-name
   ```

## Development

### Prerequisites

- Go 1.21 or later

### Building

```bash
go build ./...
```

### Testing

```bash
go test ./...
```

### Linting

```bash
go vet ./...
```

## Code Style

- Follow standard Go conventions and [Effective Go](https://go.dev/doc/effective_go)
- Use `gofmt` to format your code
- Keep exported types and functions documented with Go doc comments
- Use meaningful variable and function names

## Project Structure

```
dubbl-go/
├── dubbl.go              # Client, options, HTTP helpers
├── error.go              # Error types and helpers
├── types.go              # Shared types (models, params, responses)
├── accounts.go           # Chart of accounts service
├── invoices.go           # Invoices service
├── bills.go              # Bills service
├── ...                   # Other service files
└── examples/
    └── basic/
        └── main.go       # Usage example
```

### Adding a New Service

1. Create a new file `<service_name>.go` in the root directory
2. Define the service struct with a `client *Client` field
3. Add CRUD methods following the existing patterns
4. Add the service field to the `Client` struct in `dubbl.go`
5. Initialize the service in `NewClient()`
6. Add any new types to `types.go`

### Conventions

- All monetary values are represented as `int64` in cents (e.g., `$12.50` = `1250`)
- Tax rates and discounts use basis points (e.g., `10%` = `1000`)
- Exchange rates use 6-decimal integer representation (e.g., `1.0` = `1000000`)
- JSON field names use camelCase to match the API
- Optional parameters use pointer types (`*string`, `*int`, `*bool`)
- Use `json:"fieldName,omitempty"` for optional request fields
- Single resources are wrapped in response JSON: `{"invoice": {...}}`
- Lists use `ListResponse[T]` with `{"data": [...], "pagination": {...}}`

## Submitting Changes

1. Ensure your code compiles: `go build ./...`
2. Run the linter: `go vet ./...`
3. Run tests: `go test ./...`
4. Commit your changes with a clear message:
   ```bash
   git commit -m "feat: add support for new endpoint"
   ```
5. Push to your fork and open a pull request

### Commit Messages

Use [Conventional Commits](https://www.conventionalcommits.org/):

- `feat:` new features or endpoints
- `fix:` bug fixes
- `docs:` documentation changes
- `refactor:` code refactoring
- `test:` adding or updating tests
- `chore:` maintenance tasks

### Pull Request Guidelines

- Keep PRs focused on a single change
- Include a clear description of what changed and why
- Reference any related issues
- Ensure CI passes before requesting review

## Reporting Issues

- Use [GitHub Issues](https://github.com/dubbl-org/dubbl-go/issues) to report bugs or request features
- Include Go version, OS, and steps to reproduce for bug reports
- Check existing issues before creating a new one

## License

By contributing, you agree that your contributions will be licensed under the [Apache License 2.0](LICENSE).
