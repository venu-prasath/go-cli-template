# Contributing to projectname

Thank you for considering contributing to this project!

## Prerequisites

- [Go 1.23+](https://go.dev/dl/)
- [Task](https://taskfile.dev/installation/) (task runner)
- [golangci-lint](https://golangci-lint.run/welcome/install/)

## Getting Started

1. Fork the repository
2. Clone your fork:
   ```bash
   git clone https://github.com/yourusername/projectname.git
   cd projectname
   ```
3. Install dependencies:
   ```bash
   go mod download
   ```
4. Verify everything works:
   ```bash
   task build
   task test
   task lint
   ```

## Development Workflow

```bash
# Build the binary
task build

# Run the application
task run -- --help

# Run tests
task test

# Run tests with coverage report
task test:coverage

# Run linter
task lint

# Auto-fix lint issues
task lint:fix

# Format code
task fmt

# Clean build artifacts
task clean
```

## Submitting Changes

1. Create a feature branch from `main`:
   ```bash
   git checkout -b feature/my-feature
   ```
2. Make your changes and write tests
3. Ensure all checks pass:
   ```bash
   task lint
   task test
   ```
4. Commit your changes with a descriptive message
5. Push to your fork and open a Pull Request

## Commit Messages

Use clear, descriptive commit messages:

- `feat: add new subcommand for ...`
- `fix: resolve issue with config loading`
- `docs: update installation instructions`
- `test: add tests for ...`
- `ci: update workflow to ...`
- `chore: tidy dependencies`

## Reporting Issues

Use the GitHub issue templates to report bugs or request features.

## Code Style

This project uses `golangci-lint` for code quality. Run `task lint` before submitting a PR. The linter configuration is in `.golangci.yml`.
