package cmd

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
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
	if bin == "" {
		bin = "cx"
	}
	return fmt.Sprintf(`# cx directory-alias jump
gopath_bin=%q
cx() {
    eval "$( "$gopath_bin" "$@" )"
}
`, bin)
}

// psSnippet is the PowerShell wrapper printed by cx init on Windows. Invoke-
// Expression evaluates the cd line the binary prints on stdout. When bin is
// not the bare "cx" it is the full path, so quoting it stays correct even if
// PATH changes later.
func psSnippet(bin string) string {
	if bin == "" || bin == "cx" {
		bin = "cx.exe"
	}
	return fmt.Sprintf("function global:cx {\n    Invoke-Expression \"$( & %q @args )\"\n}\n", bin)
}

// cmdSnippet is the cmd.exe wrapper printed by cx init on Windows alongside
// the PowerShell one. Save it as cx.bat on PATH (or a doskey macro): cmd has
// no eval, so the batch file re-runs cx.exe and executes the printed cd line
// line by line. The full binary path is used when known so the batch file
// works even if PATH changes.
func cmdSnippet(bin string) string {
	target := "cx.exe"
	if bin != "" && bin != "cx" {
		target = bin
	}
	return fmt.Sprintf(`@echo off
setlocal enabledelayedexpansion

:: capture cx output and execute each printed cd line
for /f "delims=" %%%%a in ('%s %%*') do (
    %%%%a
)
endlocal
`, target)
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

// windowsBinaryPath resolves the cx.exe path for the PowerShell snippet:
// LookPath first, falling back to the running executable's path. An empty
// result means PATH resolution is left to PowerShell.
func windowsBinaryPath() string {
	if p, err := exec.LookPath("cx.exe"); err == nil && p != "" {
		return p
	}
	if self, err := os.Executable(); err == nil {
		return self
	}
	return ""
}

// shellSnippetFor returns the platform-appropriate wrapper snippet and paste
// hint: PowerShell plus cmd.exe wrappers on Windows, the POSIX function
// elsewhere.
func shellSnippetFor(goos, bin string) (snippet, hint string) {
	if goos == "windows" {
		return psSnippet(bin) + "\n" + cmdSnippet(bin),
			"add the jump function to your PowerShell profile ($PROFILE), and save the\n" +
				"batch wrapper below as cx.bat on your PATH (e.g. C:\\bin\\cx.bat) for cmd.exe:\n"
	}
	return shellSnippet(bin),
		"add the jump function to your ~/.bashrc or ~/.zshrc:\n"
}

// printShellSnippetForTest lets tests inject the binary path instead of
// resolving it via `which cx` / exec.LookPath.
var printShellSnippetForTest = func(errOut io.Writer, goos, bin string) {
	snippet, hint := shellSnippetFor(goos, bin)
	fmt.Fprintf(errOut, "\n%s\n", hint)
	fmt.Fprint(errOut, snippet)
	switch goos {
	case "windows":
		fmt.Fprintf(errOut, "\nthen restart the shell (or re-open the profile).\n")
	default:
		fmt.Fprintf(errOut, "\nthen \"source ~/.zshrc\" or open a new shell.\n")
	}
}

// printShellSnippet writes the platform wrapper to errOut (stdout must stay
// cd-line-only) with a short paste hint. Printed on every init run.
func printShellSnippet(errOut io.Writer) {
	if runtime.GOOS == "windows" {
		printShellSnippetForTest(errOut, "windows", windowsBinaryPath())
		return
	}
	printShellSnippetForTest(errOut, runtime.GOOS, binaryPath())
}
