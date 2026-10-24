package cmd

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Create $HOME/.config/cx/config.yml with an example entry",
	Long: `Create $HOME/.config/cx/config.yml if it does not exist yet.

With --force the file is overwritten with the example entry, replacing
whatever was there.

The new file contains one example entry:

  paths:
    - name: github
      path: $HOME/github

An existing config file is left untouched. Edit it by hand to add or change
entries; environment variables such as $HOME or ${HOME} are expanded when an
entry is used.`,
	Args: cobra.NoArgs,
	RunE: runInit,
}

func init() {
	initCmd.Flags().BoolP("force", "f", false, "overwrite the config file with the example entry")
	rootCmd.AddCommand(initCmd)
}

func runInit(cmd *cobra.Command, _ []string) error {
	force, err := cmd.Flags().GetBool("force")
	if err != nil {
		return err
	}
	created, path, err := InitConfigFile(force)
	if err != nil {
		return err
	}

	errOut := cmd.ErrOrStderr()
	if !created {
		fmt.Fprintf(errOut, "%s already exists, leaving it unchanged\n", path)
		fmt.Fprintf(errOut, "edit it by hand, or run \"cx init --force\" to overwrite it with the example\n")
	} else {
		fmt.Fprintf(errOut, "created %s with an example entry:\n", path)
		fmt.Fprintf(errOut, "  github -> %s\n", defaultConfigEntry)
		fmt.Fprintf(errOut, "edit the file by hand to add or change entries\n")
	}

	printShellSnippet(errOut)
	return nil
}

// shellSnippet is the cx wrapper printed by cx init. It evals the cd line
// the binary prints on stdout; a child process cannot change the parent
// shell's directory, so the function does the actual cd. The function is
// named cx (not :cx) so bash 3.2 in POSIX mode accepts it; it shadows the
// binary without recursing because the body invokes $gopath_bin.
func shellSnippet(bin string) string {
	return fmt.Sprintf(`# cx directory-alias jump
gopath_bin=%q
cx() {
    eval "$( "$gopath_bin" "$@" )"
}
`, bin)
}

// binaryPath resolves the cx binary path for the shell snippet: `which cx`
// first, falling back to the running executable's path.
func binaryPath() string {
	if out, err := exec.Command("which", "cx").Output(); err == nil {
		p := strings.TrimSpace(string(out))
		if p != "" {
			return p
		}
	}
	if self, err := os.Executable(); err == nil {
		return self
	}
	return "cx"
}

// printShellSnippetForTest lets tests inject the binary path instead of
// resolving it via `which cx` / os.Executable.
var printShellSnippetForTest = func(errOut io.Writer, bin string) {
	fmt.Fprintf(errOut, "\nadd the jump function to your ~/.bashrc or ~/.zshrc:\n\n")
	fmt.Fprint(errOut, shellSnippet(bin))
	fmt.Fprintf(errOut, "\nthen \"source ~/.zshrc\" or open a new shell.\n")
}

// printShellSnippet writes the cx wrapper to errOut (stdout must stay
// cd-line-only) with a short paste hint. Printed on every init run.
func printShellSnippet(errOut io.Writer) {
	printShellSnippetForTest(errOut, binaryPath())
}
