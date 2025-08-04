# Pluck CLI

A Go CLI application built with Cobra, following clean architecture patterns with dependency injection and interfaces for testability.

## Project Structure

```
pluck/
├── main.go                 # Entry point with config initialization
├── go.mod                  # Go module definition
├── Makefile                # Build automation
├── cmd/                    # CLI commands and root command
│   └── root.go            # Root command with dependency injection
├── common/                 # Shared types and structures
│   └── types.go           # Common data types
├── logger/                 # Logging functionality
│   └── logger.go          # Logger initialization
├── shell/                  # Shell command execution interface
│   └── shell.go           # Shell interface and implementation
└── execwrap/              # Wrapper around exec package
    └── execwrap.go        # Exec interface for testability
```

## Features

- **Cobra CLI Framework**: Professional command-line interface
- **Viper Configuration**: YAML-based configuration support
- **Structured Logging**: Using Charmbracelet log with configurable levels
- **Dependency Injection**: Clean architecture with interfaces
- **Testable Design**: All external dependencies wrapped in interfaces
- **Make Integration**: Build automation with Makefile

## Building

```bash
# Build the binary
make build

# Run tests
make test

# Format code
make fmt

# Run all checks
make dev

# Install to GOPATH/bin
make install
```

## Usage

```bash
# Show help
./pluck --help

# Show version
./pluck --version

# Run with debug logging
./pluck --log debug
```

## Configuration

The CLI looks for a configuration file at `$HOME/.config/pluck/pluck.yaml`. The configuration file is optional - the CLI will work without it.

## Adding Commands

To add new commands:

1. Create a new file in the `cmd/` directory (e.g., `cmd/mycommand.go`)
2. Define your command using Cobra patterns
3. Add the command to the root command in `cmd/root.go`
4. Access dependencies through the global `deps` variable

## Architecture

This project follows clean architecture principles:

- **Interfaces**: All external dependencies (shell, exec) are abstracted behind interfaces
- **Dependency Injection**: Dependencies are injected at the root level and passed down
- **Separation of Concerns**: Each package has a single responsibility
- **Testability**: Interfaces allow for easy mocking and testing

## Dependencies

- [Cobra](https://github.com/spf13/cobra) - CLI framework
- [Viper](https://github.com/spf13/viper) - Configuration management  
- [Charmbracelet Log](https://github.com/charmbracelet/log) - Structured logging
- [Charmbracelet Huh](https://github.com/charmbracelet/huh) - Interactive forms
- [Testify](https://github.com/stretchr/testify) - Testing toolkit