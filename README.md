# projectname

[![Go](https://img.shields.io/badge/Go-1.23+-00ADD8?style=flat&logo=go)](https://go.dev)
[![CI](https://github.com/yourusername/projectname/actions/workflows/test.yml/badge.svg)](https://github.com/yourusername/projectname/actions/workflows/test.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

A brief description of your CLI application.

## Features

- Subcommand-based CLI powered by [Cobra](https://github.com/spf13/cobra)
- YAML configuration with [Viper](https://github.com/spf13/viper)
- Structured logging with `slog`
- Shell completion (bash, zsh, fish, powershell)
- Cross-platform releases with [GoReleaser](https://goreleaser.com)
- CI/CD with GitHub Actions

## Installation

### Go Install

```bash
go install github.com/yourusername/projectname@latest
```

### From Source

```bash
git clone https://github.com/yourusername/projectname.git
cd projectname
task build
```

### Binary Releases

Download pre-built binaries from the [Releases](https://github.com/yourusername/projectname/releases) page.

## Usage

```bash
# Show help
projectname --help

# Run the example greet command
projectname greet --name "World"

# Enable verbose logging
projectname -v greet --name "World"

# Print version information
projectname version
```

## Configuration

Create a configuration file at `~/.projectname.yaml` or in the current directory:

```yaml
verbose: false
greet:
  name: World
```

Configuration can also be set via environment variables with the `PROJECTNAME_` prefix:

```bash
export PROJECTNAME_VERBOSE=true
export PROJECTNAME_GREET_NAME=Go
```

## Shell Completion

```bash
# Bash
source <(projectname completion bash)

# Zsh
source <(projectname completion zsh)

# Fish
projectname completion fish | source
```

## Development

This project uses [Task](https://taskfile.dev) as a task runner:

```bash
task build          # Build the binary
task run -- --help  # Run the application
task test           # Run tests
task lint           # Run linters
task fmt            # Format code
task clean          # Clean build artifacts
```

See all available tasks with `task --list`.

## Using This Template

1. Click **"Use this template"** on GitHub to create a new repository
2. Clone your new repository
3. Run the following to replace all placeholders:

```bash
# Replace with your values
NEW_MODULE="github.com/yourname/myapp"
NEW_PROJECT="myapp"
NEW_USERNAME="yourname"
NEW_FULLNAME="Your Full Name"

# macOS
find . -type f -not -path './.git/*' -exec sed -i '' \
  -e "s|github.com/yourusername/projectname|${NEW_MODULE}|g" \
  -e "s|projectname|${NEW_PROJECT}|g" \
  -e "s|yourusername|${NEW_USERNAME}|g" \
  -e "s|Your Name|${NEW_FULLNAME}|g" {} +

# Linux
find . -type f -not -path './.git/*' -exec sed -i \
  -e "s|github.com/yourusername/projectname|${NEW_MODULE}|g" \
  -e "s|projectname|${NEW_PROJECT}|g" \
  -e "s|yourusername|${NEW_USERNAME}|g" \
  -e "s|Your Name|${NEW_FULLNAME}|g" {} +

# Rename config references
mv .projectname.yaml .${NEW_PROJECT}.yaml 2>/dev/null || true
```

4. Run `go mod tidy` to update dependencies
5. Update this README with your project's description
6. Delete the example `cmd/greet.go` and `pkg/greeter/` when ready

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
