# cx
> Cd to any path.

A directory-alias jump tool built with Go + Cobra + Viper + survey. Aliases
live in `$HOME/.config/cx/config.yml`. Bare `cx` opens a fuzzy-filterable
picker (survey.Select, vim keys), and the `cx` shell function evals the
`cd "path"` line it prints — a child process cannot change its parent shell's
directory, so the shell function does the actual `cd`.

`cx` writes **only** `cd "..."` lines to stdout. Help, version, prompts,
`cx list`, `--dry-run` output and errors all go to stderr, so the wrapper can
eval stdout unconditionally.

Per-platform setup (macOS/Linux, Windows PowerShell, Windows cmd.exe) lives in
[docs/config-guide.md](docs/config-guide.md).

## Build & install

```shell
# build ./dist/cx
pnpm build            # or: npm run build

# put the binary on PATH
npm run bin:link      # symlink dist/cx -> /usr/local/bin/cx
```

Create the config file with one example entry:

```shell
cx init
# created /Users/me/.config/cx/config.yml with an example entry:
#   github -> $HOME/github
# it also prints the cx shell snippet below, ready to paste
# edit the file by hand to add or change entries
# cx init --force overwrites the config with the example entry
```

`cx init` is non-destructive: if the config already exists it reports that and
changes nothing. `cx init --force` recreates it with the example entry
(`github -> $HOME/github`), replacing whatever was there. It does not touch
your shell rc files. Every `cx init` run (create, exists or `--force`) also
prints the `cx` wrapper snippet below to stderr, with `gopath_bin` resolved
via `which cx` (falling back to the running executable's path).

Add the jump function to `~/.bashrc` or `~/.zshrc` manually:

```shell
# cx directory-alias jump
gopath_bin="/usr/local/bin/cx"
cx() {
    eval "$( "$gopath_bin" "$@" )"
}
```

Use the absolute path of your binary as `gopath_bin` (on macOS/Linux
`which cx` prints it). Then `source ~/.zshrc` or open a new shell. The same
snippet is in `scripts/gopath.sh` if you prefer to source a file.

The function intentionally shadows the binary, but it never recurses: the
body invokes `$gopath_bin`, the resolved binary path. `cx init` and
`cx list` still work through the wrapper because their output goes to stderr
and eval of empty stdout is a no-op. (The function is named `cx`, not `:cx`,
because bash 3.2 in POSIX mode rejects `:cx` as a function name.)

The command substitution is quoted (`eval "$( ... )"`) so paths containing
repeated spaces or tabs survive word splitting.

**Exit status caveat:** the wrapper returns the status of `eval`, not of the
binary, so a failed jump (for example `cx -e` on a moved directory) still
exits 0 in an interactive shell. Run `"$gopath_bin" -e` directly when you
need the exit code.

## Windows

The binary builds for Windows and the core commands work as-is:

```shell
pnpm build:windows       # dist/cx-windows-amd64.exe, or:
go build -o cx.core.exe .
```

Save the built exe as **`cx.core.exe`** (e.g. `C:\bin\cx.core.exe`) — not
`cx.exe`. The name matters twice: `.exe` is required because PowerShell's `&`
refuses non-executable extensions (`.bin` fails with "操作不被支持"), and the
distinctive name keeps PATHEXT from ever resolving bare `cx` to the binary —
`cx` then resolves to the `cx.cmd` wrapper that `cx init` writes next to the
binary, so both cmd.exe and PowerShell wrap the output instead of running the
exe bare.

- **Config path**: `%USERPROFILE%\.config\cx\config.yml` (the `.config/cx`
  dot-directory is legal on Windows). `$HOME` is often unset on Windows, so a
  literal `$HOME` in a config entry falls back to the user's home directory
  (`os.UserHomeDir()`, which reads `USERPROFILE`); `~` expansion works the
  same way. Env-var syntax in config entries is `$VAR` / `${VAR}` only —
  cmd.exe-style `%VAR%` is **not** supported.
- **PowerShell**: add a function to your profile so the printed `cd` line is
  evaluated — `cx init` prints this snippet automatically on Windows (with
  the resolved `cx.core.exe` path), paste it into your `$PROFILE`:
  ```powershell
  function global:cx {
      Invoke-Expression "$( & C:\bin\cx.core.exe @args )"
  }
  ```
  The output is a double-quoted `cd "path"` line. The binary escapes `\`,
  `"`, `$` and `` ` `` for POSIX shells, and PowerShell treats `` ` `` (not
  `\`) as its escape character, so paths containing a backtick or `$` may not
  evaluate correctly. This has not been verified on a real Windows machine —
  please test your own paths (especially UNC paths like `\\server\share`)
  before relying on it.
- **cmd.exe**: with the binary saved as `cx.core.exe`, `cx init` writes a
  **`cx.cmd`** wrapper next to it (`%~dp0cx.core.exe` inside, CRLF, no
  `setlocal` — verified it breaks for /f cd execution). PATHEXT then resolves
  `cx` to the wrapper, so **both bare `cx` (interactive picker) and
  `cx <alias>` go through the for /f capture and actually jump**. If an old
  `cx.bat` or `cx.exe` sits in the same directory, DELETE it: PATHEXT runs
  `.BAT` before `.CMD`, so it would shadow the wrapper (and the exe would
  bypass it entirely). `cx init` warns about that; `cx init --force`
  overwrites the wrapper.
- **Alias jump (all shells)**: `cx <alias>` skips the picker and prints the
  cd line for that alias directly — useful in scripts and anywhere a wrapper
  evals stdout (POSIX eval, PowerShell `Invoke-Expression`, the cx.cmd
  wrapper). Unknown aliases fail with a `cx list` hint.
- The bash/zsh `cx` wrapper and `npm run bin:link` are POSIX-only.

## Usage

```shell
cx                    # interactive picker; prints cd "path" on stdout
                      # (with the wrapper function defined it also changes
                      #  the shell's directory)
cx github             # jump straight to the "github" alias, no picker
cx -d                 # dry run: chosen path goes to stderr, nothing to eval
cx -e                 # fail if the chosen directory no longer exists
cx list               # sorted NAME -> DIRECTORY table (paths expanded)
cx init               # create the config with an example entry
cx init --force       # overwrite the config with the example entry
cx --version          # print the version
```

| Command | Arguments | Description |
| --- | --- | --- |
| `cx` | `[-d] [-e] [alias]` | Interactive picker; with an alias, jump directly to it (no picker, works when stdin is not a terminal) |
| `cx list` | none | Print entries sorted by name, with paths expanded (to stderr) |
| `cx init` | `[-f]` | Create the config file with one example entry if absent; `--force` overwrites it |

Flags (root command only):

| Flag | Short | Meaning |
| --- | --- | --- |
| `--dry-run` | `-d` | Print only the chosen path **to stderr**; no `cd` line |
| `--exists` | `-e` | Fail unless the chosen directory exists and is a directory |

`--dry-run` writes to stderr on purpose: the wrapper evals stdout, so a bare
path on stdout would be executed as a command. Prompts, errors, `cx list` and
`--dry-run` output go to stderr; stdout only ever contains a `cd "..."` line.

## Config

`$HOME/.config/cx/config.yml`:

```yaml
paths:
  - name: backup
    path: ~/github/macos-backup
  - name: katana-web
    path: ~/work-pearus/katana-web
  - name: katana-server
    path: $HOME/work-pearus/katana-server
```

Paths are stored literally and expanded when used (by `cx` and `cx list`):

- `$VAR` and `${VAR}` expand from the environment (`$HOME/github`,
  `${HOME}/github`); on Windows an unset `$HOME` falls back to the user's
  home directory.
- A leading `~` expands to your home directory.

Expansion happens at use time because the `cd` command is double-quoted, which
prevents the shell from expanding anything.

Relative paths are resolved against the process's current working directory at
the moment `cx` runs (so the wrapper resolves them relative to the directory
you call it from, not the config file). `~user` (another user's home) is **not**
expanded — only a bare leading `~` is. Newlines in a path are rejected because
they cannot survive a single command line.

Duplicate names are allowed: the picker shows `name  (path)` for each entry and
the selected index decides which entry is used.

The file is managed by hand after `cx init`; saving never happens implicitly.

## Argument passthrough

The snippet forwards `"$@"` verbatim to the binary, so every argument and flag
reaches the program unchanged (`cx -d -e` behaves the same through the
wrapper). Paths are
printed double-quoted with `\`, `"`, `$` and backticks escaped, so directories
containing spaces or shell metacharacters work.

## Development

```shell
npm run start                 # go run main.go
go test ./...                 # unit tests
go build ./...
```

Layout:

- `main.go` / `cmd/root.go` — entry point and the interactive jump flow
- `cmd/init.go` — creates the config file with an example entry
- `cmd/list.go` — sorted listing
- `cmd/paths.go` — config load and path expansion
- `internal/picker/picker.go` — survey.Select prompt
- `scripts/gopath.sh` — optional shell snippet
