package cmd

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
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

	// On Windows the cmd.exe wrapper is written to disk next to the binary;
	// the PowerShell wrapper stays manual (it belongs in $PROFILE).
	if runtime.GOOS == "windows" {
		batWrote, batPath, err := writeBatFile(force)
		if err != nil {
			return err
		}
		if batWrote {
			fmt.Fprintf(errOut, "created %s (cmd.exe wrapper; jump with \"cx.bat <alias>\")\n", batPath)
		} else {
			fmt.Fprintf(errOut, "%s already exists, leaving it unchanged (use --force to overwrite)\n", batPath)
		}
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

// cmdSnippet is the cx.bat wrapper content written by cx init on Windows.
// cmd has no eval, so the batch file re-runs cx.exe and executes each printed
// cd line. The alias must be passed explicitly: the for /f pipe leaves cx.exe
// without a console on stdin, so the picker cannot run there. No setlocal —
// with it the for /f body does not execute the captured cd line in some
// environments (verified live over SSH on Windows Server 2025).
func cmdSnippet() string {
	return `@echo off

:: cx.bat - cmd.exe wrapper for the cx directory jumper.
::
:: Usage: cx.bat <alias>
::   e.g.  cx.bat github
::
:: Pass the alias explicitly: the interactive picker needs a real console on
:: stdin, and this wrapper's for /f pipes cx.exe's stdin, so bare "cx.bat"
:: cannot show the picker. cx.exe detects that and fails with a hint.
:: Use the PowerShell function for the interactive picker.
::
:: NOTE: no "setlocal" here. With setlocal the for /f body does not execute
:: the captured cd line under some environments (verified live over SSH on
:: Windows Server 2025); without it the jump works.

for /f "delims=" %%a in ('cx.exe %*') do (
    %%a
)
` + "\r\n"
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
// hint: the PowerShell function on Windows (cx.bat is written to disk
// separately), the POSIX function elsewhere.
func shellSnippetFor(goos, bin string) (snippet, hint string) {
	if goos == "windows" {
		return psSnippet(bin),
			"add the jump function to your PowerShell profile ($PROFILE):\n"
	}
	return shellSnippet(bin),
		"add the jump function to your ~/.bashrc or ~/.zshrc:\n"
}

// executableForTest lets tests inject the running binary's path so the bat
// write can be exercised on non-Windows platforms.
var executableForTest = os.Executable

// writeBatFile writes the cx.bat wrapper next to the running binary on
// Windows and reports whether it wrote the file. Existing files are left
// untouched unless force is set. Returns the written (or existing) path.
func writeBatFile(force bool) (wrote bool, path string, err error) {
	self, err := executableForTest()
	if err != nil {
		return false, "", fmt.Errorf("resolve executable: %w", err)
	}
	batPath := filepath.Join(filepath.Dir(self), "cx.bat")

	if !force {
		if _, err := os.Stat(batPath); err == nil {
			return false, batPath, nil
		} else if !errors.Is(err, fs.ErrNotExist) {
			return false, batPath, fmt.Errorf("stat %s: %w", batPath, err)
		}
	}
	// CRLF: cmd.exe batch files are conventionally CRLF-terminated.
	if err := os.WriteFile(batPath, []byte(cmdSnippet()), 0o644); err != nil {
		return false, batPath, fmt.Errorf("write %s: %w", batPath, err)
	}
	return true, batPath, nil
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

// writeBatFileForTest lets tests stub the bat write on non-Windows platforms.
var writeBatFileForTest = writeBatFile

// printShellSnippet writes the platform wrapper to errOut (stdout must stay
// cd-line-only) with a short paste hint. Printed on every init run.
func printShellSnippet(errOut io.Writer) {
	if runtime.GOOS == "windows" {
		printShellSnippetForTest(errOut, "windows", windowsBinaryPath())
		return
	}
	printShellSnippetForTest(errOut, runtime.GOOS, binaryPath())
}
