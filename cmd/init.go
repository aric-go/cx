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

	"cx/internal/assets"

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
		printWindowsSetup(errOut, force)
	}

	printShellSnippet(errOut)
	return nil
}

// printWindowsSetup writes the cx.cmd wrapper (unless it exists) and prints
// the setup checklist for the cx.core.exe layout: the binary must be named
// cx.core.exe so "cx" resolves to the wrapper, and an old cx.bat must be
// deleted because PATHEXT runs .BAT before .CMD.
func printWindowsSetup(errOut io.Writer, force bool) {
	self, err := executableForTest()
	dir := "the binary directory"
	name := filepath.Base(self)
	if err == nil {
		dir = filepath.Dir(self)
	}
	if name != "cx.core.exe" {
		fmt.Fprintf(errOut, "note: rename %s to cx.core.exe in %s so \"cx\" resolves to the cx.cmd wrapper\n", name, dir)
	}

	wrote, cmdPath, err := writeCmdWrapper(force)
	if err != nil {
		fmt.Fprintf(errOut, "warning: could not write cx.cmd: %v\n", err)
	} else if wrote {
		fmt.Fprintf(errOut, "created %s (cmd.exe wrapper; \"cx\" and \"cx <alias>\" both jump now)\n", cmdPath)
	} else {
		fmt.Fprintf(errOut, "%s already exists, leaving it unchanged (use --force to overwrite)\n", cmdPath)
	}

	if dir != "the binary directory" {
		if _, err := os.Stat(filepath.Join(dir, "cx.bat")); err == nil {
			fmt.Fprintf(errOut, "warning: delete the old %s — PATHEXT runs .BAT before .CMD, so it would shadow cx.cmd\n", filepath.Join(dir, "cx.bat"))
		}
	}
	fmt.Fprintf(errOut, "PowerShell: paste the function below into your $PROFILE (calls cx.core.exe directly)\n")
}

// shellSnippet is the cx wrapper printed by cx init on POSIX, built from the
// embedded snippet template. It evals the cd line the binary prints on
// stdout; a child process cannot change the parent shell's directory, so the
// function does the actual cd. The function is named cx (not :cx) so bash 3.2
// in POSIX mode accepts it; it shadows the binary without recursing because
// the body invokes $gopath_bin.
func shellSnippet(bin string) string {
	if bin == "" {
		bin = "cx"
	}
	return assets.SnippetPOSIX(quoteIfNeeded(bin))
}

// quoteIfNeeded double-quotes the path for POSIX (matching the previous
// gopath_bin=%q rendering) unless it is already quoted.
func quoteIfNeeded(bin string) string {
	if strings.HasPrefix(bin, `"`) && strings.HasSuffix(bin, `"`) {
		return bin
	}
	return fmt.Sprintf("%q", bin)
}

// psSnippet is the PowerShell wrapper printed by cx init on Windows, built
// from the embedded snippet template. Invoke-Expression evaluates the cd
// line the binary prints on stdout. The real binary is cx.core.exe next to
// the cx.cmd wrapper; bin is its full path so the function works regardless
// of PATH.
func psSnippet(bin string) string {
	if bin == "" {
		bin = `C:\bin\cx.core.exe`
	}
	return assets.SnippetPowerShell(quoteIfNeeded(bin))
}

// cmdSnippet is the cx.cmd wrapper content written by cx init on Windows,
// loaded from the embedded template. cmd has no eval, so the batch file
// re-runs the real binary (cx.core.exe, a sibling of this file via %~dp0) and
// executes each printed cd line. With the exe named cx.core.exe, "cx" resolves
// via PATHEXT to this wrapper, so both interactive and alias jumps work in
// cmd. No setlocal — with it the for /f body does not execute the captured
// cd line in some environments (verified live over SSH on Windows Server
// 2025).
func cmdSnippet() string {
	// CRLF: cmd.exe batch files are conventionally CRLF-terminated.
	return strings.ReplaceAll(assets.CmdWrapper(), "\n", "\r\n")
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

// windowsBinaryPath resolves the real binary's full path for the PowerShell
// snippet: os.Executable points at the running binary (cx.core.exe on the
// target layout); exec.LookPath("cx.core.exe") is a fallback for wrapped runs.
func windowsBinaryPath() string {
	if p, err := exec.LookPath("cx.core.exe"); err == nil && p != "" {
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

// executableForTest lets tests inject the running binary's path so the cmd
// wrapper write can be exercised on non-Windows platforms.
var executableForTest = os.Executable

// writeCmdWrapper writes the cx.cmd wrapper next to the running binary on
// Windows and reports whether it wrote the file. Existing files are left
// untouched unless force is set. Returns the written (or existing) path.
func writeCmdWrapper(force bool) (wrote bool, path string, err error) {
	self, err := executableForTest()
	if err != nil {
		return false, "", fmt.Errorf("resolve executable: %w", err)
	}
	cmdPath := filepath.Join(filepath.Dir(self), "cx.cmd")

	if !force {
		if _, err := os.Stat(cmdPath); err == nil {
			return false, cmdPath, nil
		} else if !errors.Is(err, fs.ErrNotExist) {
			return false, cmdPath, fmt.Errorf("stat %s: %w", cmdPath, err)
		}
	}
	// CRLF: cmd.exe batch files are conventionally CRLF-terminated.
	if err := os.WriteFile(cmdPath, []byte(cmdSnippet()), 0o644); err != nil {
		return false, cmdPath, fmt.Errorf("write %s: %w", cmdPath, err)
	}
	return true, cmdPath, nil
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
