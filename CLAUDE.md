# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Go CLI application built with Cobra that follows a clean architecture pattern. The project uses Go 1.21.0 and implements a command-line interface with configuration management.

## Development Commands

### Building and Running
```shell
# Run the application
npm run start

# Build for current platform
npm run build

# Build for specific platforms
npm run build:macos
npm run build:linux
npm run build:windows

# Run with version flag
npm run start -- --version

# Install/uninstall binary to system PATH
npm run bin:link
npm run bin:unlink
```

### Testing
```shell
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run tests for a specific package
go test ./internal/config
```

### Dependency Management
```shell
# Tidy dependencies
npm run tidy

# Other Go mod commands
go mod download
go mod verify
```

## Architecture

### Project Structure
- `main.go` - Entry point that calls `cmd.Execute()`
- `cmd/` - Cobra command definitions
  - `root.go` - Root command with CLI setup and initialization
- `internal/config/` - Configuration management
  - `config.go` - Viper-based configuration initialization
- `internal/assets/` - Configuration files
  - `strings.yml` - Application strings and messages
- `dist/` - Build output directory for compiled binaries
- `package.json` - NPM scripts for building, running, and managing the project

### Key Components

**CLI Framework**: Uses Cobra for command structure and Viper for configuration management

**Build System**: Uses NPM scripts as a task runner for Go commands with cross-compilation support

**Configuration System**:
- Config loaded from `internal/assets/strings.yml` via Viper
- Uses `InitConfig()` to set up configuration paths and reading
- Config values accessed via `viper.GetString()` and similar methods

**Command Structure**:
- Root command defined in `cmd/root.go`
- Version hardcoded as "1.0.0" in root command
- Welcome message and app description loaded from config

### Adding New Commands
1. Create new command files in `cmd/` directory using Cobra CLI:
   ```shell
   cobra-cli add <command-name>
   ```
2. Commands will automatically be registered with the root command
3. Access configuration using Viper in command implementations

### Configuration
- Configuration files use YAML format
- App strings, welcome messages, and descriptions stored in `strings.yml`
- Config initialization happens automatically when importing `config` package