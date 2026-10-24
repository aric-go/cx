# cx shell function for bash / zsh.
#
# `cx init` prints this snippet too; prefer sourcing the file so updates to
# it apply on your next shell. Edit gopath_bin below to the absolute path of
# your cx binary (on macOS/Linux `which cx`), then add
#
#   source /path/to/cx/scripts/gopath.sh
#
# to ~/.bashrc or ~/.zshrc and open a new shell.
#
# The function is intentionally named `cx` (it shadows the binary): the body
# invokes $gopath_bin, the resolved binary path, so it never recurses. It
# evals the output of the bare interactive command, which contains only a
# `cd "..."` line; "$@" is forwarded so no arguments or flags are lost.
# `cx list` and `cx init` still work through the wrapper because their
# output goes to stderr and eval of empty stdout is a no-op. The command
# substitution is quoted so paths with repeated spaces or tabs survive.
# NOTE: the function returns eval's status, not cx's, so `cx -e` failures
# still exit 0; run "$gopath_bin" -e directly when you need the exit code.

# cx directory-alias jump
gopath_bin="/usr/local/bin/cx"
cx() {
    eval "$( "$gopath_bin" "$@" )"
}
