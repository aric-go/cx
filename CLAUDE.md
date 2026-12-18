# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Go CLI directory-alias jumper built with Cobra, Viper and survey.
Bare `cx` shows an interactive picker and prints a `cd "path"` line; a `cx`
shell function evals that output to change directory. Windows setup is
**PowerShell-only** — cmd.exe is not supported.

## Build and Development Commands

npm scripts delegate to [`justfile`](justfile) recipes:

```shell
npm run start                 # go run main.go
npm run build                 # just macos-build -> dist/cx
npm run build:linux           # just linux-build
npm run build:windows         # just windows-build
npm run bin:link              # symlink dist/cx -> /usr/local/bin/cx
npm run bin:unlink
npm run tidy                  # just tidy -> go mod tidy
just test                     # go test ./...
go test -v ./...
```

Cross-platform composite targets: `just build-unix-like`, `just build-all`.
Deployment: `just deploy-windows`, `just deploy-linux`, `just config-to-*`.

**Version**: `package.json` is the single source of truth. `vstamp.yaml`
syncs it into `cmd/root.go`'s `version` var; build ldflags inject
`-X cx/cmd.version=<ver>` from `vst show`. `.release-it.json` automates bump
(`vst sync`) and release. `.goreleaser.yaml` builds darwin/linux/windows
archives with the same ldflags.

## Project Architecture

The layout follows a clean split: `cmd/` holds thin Cobra command definitions;
`utils/` holds reusable business logic.

### Project Structure

- `main.go` — Entry point that calls `cmd.Execute()`
- `cmd/` — Thin Cobra commands, registered on `rootCmd` in `init()`
  - `root.go` — Root command (`cx [alias]`), flags (`-d/--dry-run`,
    `-e/--exists`), jump orchestration, `cdOut` writer, version var,
    `Execute()`. Cobra output goes to stderr so stdout carries only cd lines.
  - `init.go` — `cx init`: creates the config via `utils.InitConfigFile`,
    prints the platform shell snippet (`--force` overwrites).
  - `list.go` — `cx list`: sorted NAME/DIRECTORY table (printed to stderr).
- `utils/` — Reusable logic
  - `config.go` — `DirEntry`, `ConfigPath`, `LoadDirs`/`LoadDirsFrom`,
    `SaveDirsTo`, `SortedDirs`, `NormalizeDir`, `ExpandHome`, `InitConfigFile`
  - `shell.go` — `FormatCdLine`, snippet rendering, binary path resolution
  - `console_windows.go` / `console_other.go` / `terminal.go` — console/TTY
    detection (GetConsoleMode on Windows, ModeCharDevice elsewhere)
- `internal/picker/` — survey.Select prompt (vim keys, fuzzy filter)
- `internal/assets/` — Embedded POSIX / PowerShell snippet templates
- `scripts/gopath.sh` — Optional POSIX shell snippet
- `dist/` — Build output directory
- `os-config/` — Per-OS path configs for deployment

### Key Components

**CLI Framework**: Cobra for commands, Viper for config reads, survey for the picker.

**Configuration System**:
- Aliases live in `$HOME/.config/cx/config.yml` under a `paths:` list.
- Read with a per-call `viper.New()` + `UnmarshalKey("paths", ...)`; old
  `dirs:`-keyed files read as empty (no backward compatibility).
- Written with yaml.v3 and `SetIndent(2)` for the 2-space list layout.
- Paths are stored literally and expanded only when used (`$VAR`, `${VAR}`,
  leading `~`); an unset `$HOME` falls back to `os.UserHomeDir()`.

**Command/Logic Separation**: Commands in `cmd/` must not implement business
logic. Put reusable helpers in `utils/` and expose them with exported names;
keep test seams (injectable vars) in `cmd/` where they stub command behavior.

**stdout Discipline**: The wrapper evals stdout, so only `cd "..."` lines and
`--dry-run` output belong in command writers. Help, version, prompts, errors
and `cx list` go to stderr (`Execute` sets `rootCmd.SetOut(os.Stderr)`).

### Adding New Commands

1. Create the command file in `cmd/`, register it with `rootCmd.AddCommand()`.
2. Put any reusable logic in `utils/` and call it from `RunE`.
3. Write informational output to `cmd.ErrOrStderr()`; only cd lines to `cdOut`.
4. Add tests: command flow in `cmd/*_test.go`, pure logic in `utils/*_test.go`.

### Windows PowerShell

The binary is plain `cx.exe`. `cx init` prints a `global:cx` PowerShell
function that `Invoke-Expression`s the captured stdout; paste it into
`$PROFILE`. There is no cmd.exe wrapper: `internal/assets` embeds only POSIX
and PowerShell snippets, and no `cx.cmd` / `cx.core.exe` is produced.
