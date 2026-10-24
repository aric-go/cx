# cx shell function for bash / zsh.
#
# cx init no longer prints this snippet, so add it manually: edit gopath_bin
# below to the absolute path of your cx binary (on macOS/Linux `which cx`),
# then add
#
#   source /path/to/cx/scripts/gopath.sh
#
# to ~/.bashrc or ~/.zshrc and open a new shell.
#
# The function is named `:cx` so the binary stays reachable as `cx`. It evals
# the output of the bare interactive command, which contains only a `cd "..."`
# line; "$@" is forwarded so no arguments or flags are lost. The command
# substitution is quoted so paths with repeated spaces or tabs survive.
# NOTE: the function returns eval's status, not cx's, so `:cx -e` failures
# still exit 0; run `cx -e` directly when you need the exit code.

# cx directory-alias jump
gopath_bin="/usr/local/bin/cx"
function :cx() {
    eval "$( "$gopath_bin" "$@" )"
}
