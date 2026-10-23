# cx
> Cd to any path.

A directory-alias jump tool built with Go + Cobra + Viper. Aliases are stored
in a YAML file at `$HOME/gopath.yaml`; `cx goto` prints `cd "path"` commands
that a small shell function evaluates, because a child process cannot change
its parent shell's directory.

## Build & install

```shell
# build ./dist/cx
pnpm build            # or: npm run build

# put the binary on PATH
npm run bin:link      # symlink dist/cx -> /usr/local/bin/cx

# one-time shell setup: append the wrapper to your rc file
echo 'source /absolute/path/to/cx/scripts/gopath.sh' >> ~/.zshrc   # or ~/.bashrc
exec $SHELL
```

The wrapper is required for `goto` to actually change directory. Run
`command cx ...` whenever you deliberately want to bypass it.

## Usage

### Add aliases

```shell
cx init
# Alias: work
# Directory: ~/code/work
# Alias: blog
# Directory: /Users/me/sites/my blog
# Alias:            <- empty input ends the loop
# saved 2 alias(es) to /Users/me/gopath.yaml
```

Existing aliases are kept; add `--overwrite` to replace the directory of a
key that already exists:

```shell
cx init --overwrite
```

Relative directory input is resolved against the current directory, and `~`
is expanded at `init` time.

Config file format (`$HOME/gopath.yaml`):

```yaml
paths:
  work: /Users/me/code/work
  blog: /Users/me/sites/my blog
```

### List aliases

```shell
cx list
# ALIAS  DIRECTORY
# blog   /Users/me/sites/my blog
# work   /Users/me/code/work
```

### Jump

```shell
cx goto work                 # cd "/Users/me/code/work"
cx goto work blog            # two cd lines; the shell ends up in blog
cx goto -e work              # verify the directory exists, then cd
cx goto -d work              # dry run: print the bare path, no cd
cx goto -d -e work blog      # flags combine; prints both paths
cx goto                      # interactive numbered selection
cx goto -e nope              # error: unknown alias(es): nope
```

Flag reference:

| Flag | Short | Meaning |
| --- | --- | --- |
| `--dry-run` | `-d` | Print only the target path(s); no `cd` line |
| `--exists` | `-e` | Fail unless every target directory exists and is a directory |

## Argument and flag passthrough

`gopath.sh` defines a `cx` function that calls `command cx "$@"` and evals
only lines that start with `cd "`. `"$@"` forwards every positional argument
and flag verbatim, in order, so multiple positional args and multiple flags
survive:

```shell
cx() {
  ...
  output=$(command cx "$@") || return $?
  ...
  cd\ \"*) eval "$line" ;;
}
```

Because the program prints one `cd` per alias, passing several aliases emits
several `cd` lines in order; the shell simply ends in the last directory. This
is intentional and not blocked: `cx goto work blog` = `cd work && cd blog`.

Paths are printed double-quoted, with `\`, `"`, `$` and backticks escaped, so
directories containing spaces or shell metacharacters work.

## Commands

| Command | Arguments | Description |
| --- | --- | --- |
| `cx init` | `[--overwrite]` | Interactively add aliases; empty alias ends input |
| `cx list` | none | Print aliases sorted by name |
| `cx goto` | `[alias...] [--dry-run] [--exists]` | Print `cd` command(s); zero aliases starts interactive selection |

## Development

```shell
npm run start                 # go run main.go
go test ./...                 # unit tests
go build ./...
```

Layout:

- `main.go` — entry point
- `cmd/root.go` — root `cx` command
- `cmd/init.go` — interactive alias entry
- `cmd/list.go` — sorted alias listing
- `cmd/goto.go` — cd-line output, flags, interactive selection
- `cmd/paths.go` — shared config load/save for `$HOME/gopath.yaml`
- `scripts/gopath.sh` — bash/zsh wrapper
