#!/usr/bin/env bash
# cx shell wrapper for bash / zsh.
#
# Source this file from ~/.bashrc or ~/.zshrc:
#
#   source /path/to/cx/scripts/gopath.sh
#
# Why a wrapper is needed: a child process cannot change its parent shell's
# working directory, so `cx goto` prints `cd "path"` lines and this function
# evals them. "$@" forwards every positional argument and flag unchanged, so
# `cx goto -e work blog` behaves exactly like the binary would.
#
# Only lines beginning with `cd "` are executed; everything else (the `list`
# table, `init` prompts, `--dry-run` paths) is passed through to the terminal.
cx() {
  local output line
  output=$(command cx "$@") || return $?

  if [ -z "$output" ]; then
    return 0
  fi

  while IFS= read -r line; do
    case "$line" in
      cd\ \"*) eval "$line" ;;
      *) printf '%s\n' "$line" ;;
    esac
  done <<< "$output"
}
