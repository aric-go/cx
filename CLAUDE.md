# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Go CLI directory-alias jumper built with Cobra, Viper and survey.
The project uses Go 1.21.0. Bare `cx` shows an interactive picker and prints a
`cd "path"` line; a `:cx` shell function evals that output to change directory.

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
go test ./cmd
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
  - `root.go` - Root command: bare `cx` runs the interactive jump (`-d/--dry-run`,
    `-e/--exists`); routes cobra output to stderr so stdout carries only cd lines
  - `init.go` - `cx init`: creates the config file with an example entry
    (`--force` overwrites an existing file)
  - `list.go` - `cx list`: sorted NAME/DIRECTORY table (printed to stderr)
  - `paths.go` - Config layer: `$HOME/.config/cx/config.yml`, `paths:` list of
    `{name, path}`, path expansion (`$VAR`, `${VAR}`, leading `~`)
- `internal/picker/` - survey.Select prompt (vim keys, fuzzy filter) returning
  the selected index
- `scripts/gopath.sh` - optional `:cx` shell snippet
- `dist/` - Build output directory for compiled binaries
- `package.json` - NPM scripts for building, running, and managing the project

### Key Components

**CLI Framework**: Uses Cobra for command structure and Viper for configuration management

**Build System**: Uses NPM scripts as a task runner for Go commands with cross-compilation support

**Configuration System**:
- Aliases live in `$HOME/.config/cx/config.yml` under a `paths:` list
- Read with a per-call `viper.New()` + `UnmarshalKey("paths", ...)`; old
  `dirs:`-keyed files simply read as empty (no backward compatibility)
- Written with yaml.v3 and `SetIndent(2)` for the 2-space list layout
- No bundled strings/assets; nothing is loaded at startup
- Paths are stored literally and expanded only when used

**Command Structure**:
- Root command defined in `cmd/root.go` (version "1.0.0", completion command disabled)
- `cx init` writes an example entry only when the config file is absent;
  `cx init --force` overwrites the file with the example entry

### Adding New Commands
1. Create new command files in `cmd/` directory using Cobra CLI:
   ```shell
   cobra-cli add <command-name>
   ```
2. Commands will automatically be registered with the root command
3. Access entries through `LoadDirs()` in `cmd/paths.go`; write output to
   stderr unless it is the `cd` line destined for the wrapper's `eval`

### Configuration
- Config file: `$HOME/.config/cx/config.yml` (YAML, `paths:` list)
- Created by `cx init` with `github -> $HOME/github`; edited by hand afterwards
- `$VAR`/`${VAR}` and a leading `~` are expanded when an entry is used