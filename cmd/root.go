package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"

	"cx/internal/picker"

	"github.com/spf13/cobra"
)

// cdOut receives the cd line produced by a successful jump. The cx wrapper
// evals stdout, so this is the only thing cx ever writes there: help, version,
// prompts, --dry-run output and errors all go to stderr (see Execute).
var cdOut io.Writer = os.Stdout

// rootCmd represents the base command when called without any subcommands.
// Running bare `cx` opens the interactive directory picker and prints the
// cd line for the selection.
var rootCmd = &cobra.Command{
	Use:     "cx [alias]",
	Short:   "Cd to any path.",
	Version: "1.0.0",
	Long: `Pick a directory alias interactively and print its cd command.

Run bare "cx" (usually as the "cx" shell function documented in the README)
to filter the configured directories and jump to one. Pass an alias name to
skip the picker: "cx github" prints the cd line for that entry. The alias
form is required where stdin is not a terminal (e.g. the cmd.exe wrapper,
which cannot give the picker a console).`,
	Example: `  cx            # pick a directory, print cd "path"
  cx github     # jump straight to the "github" alias, no picker
  cx -d         # print the chosen path to stderr only
  cx list       # show all entries
  cx init       # create the config file with an example entry`,
	// One optional alias: with no argument the interactive picker runs, with
	// one the alias is resolved directly. More than one is a usage error.
	Args: cobra.MaximumNArgs(1),
	// A bad invocation is a usage error; the wrapper evals stdout, so cobra's
	// usage dump must not land there.
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runJump(cmd, args)
	},
	// The cx wrapper evals stdout, so only cd lines belong there. Disabling
	// the generated completion command avoids shipping help-style output.
	CompletionOptions: cobra.CompletionOptions{DisableDefaultCmd: true},
}

func init() {
	// cobra adds -v/--version automatically because Version is set.
	rootCmd.Flags().BoolP("dry-run", "d", false, "print the chosen path to stderr instead of a cd command")
	rootCmd.Flags().BoolP("exists", "e", false, "verify the chosen directory exists before printing")
}

// runJump picks an entry (interactively, or by alias when one is given), then
// prints its cd line.
func runJump(cmd *cobra.Command, args []string) error {
	dryRun, err := cmd.Flags().GetBool("dry-run")
	if err != nil {
		return err
	}
	checkExists, err := cmd.Flags().GetBool("exists")
	if err != nil {
		return err
	}

	dirs, err := LoadDirs()
	if err != nil {
		return err
	}

	var entry DirEntry
	if len(args) == 1 {
		entry, err = lookupEntry(dirs, args[0])
		if err != nil {
			return err
		}
	} else {
		if !stdinIsTTY() {
			return errors.New(`no alias given and stdin is not a terminal; run "cx <alias>" (see "cx list")`)
		}
		entry, err = selectEntry(dirs)
		if err != nil {
			// Ctrl-C / ESC in the picker: exit quietly with no output.
			if errors.Is(err, picker.ErrAborted) {
				return nil
			}
			return err
		}
	}

	dir, err := normalizeDir(entry.Path)
	if err != nil {
		return fmt.Errorf("name %q: %w", entry.Name, err)
	}

	if checkExists {
		info, err := os.Stat(dir)
		if err != nil {
			return fmt.Errorf("name %q: %s does not exist", entry.Name, dir)
		}
		if !info.IsDir() {
			return fmt.Errorf("name %q: %s is not a directory", entry.Name, dir)
		}
	}

	// --dry-run must not pollute stdout: the wrapper evals stdout, so a bare
	// path there would be executed as a command. The path goes to stderr.
	if dryRun {
		fmt.Fprintln(cmd.ErrOrStderr(), dir)
		return nil
	}

	fmt.Fprintln(cdOut, formatCdLine(dir))
	warnUnwrappedCd(cmd)
	return nil
}

// runtimeGOOS mirrors runtime.GOOS as a variable so tests can stub the
// windows-only hint branch on any platform.
var runtimeGOOS = runtime.GOOS

// warnUnwrappedCd prints a stderr hint when the cd line cannot have been
// eval-ed by any wrapper. On Windows, plain `cx` (bare or with an alias)
// resolves via PATHEXT to cx.exe — EXE beats BAT — so unless stdout is
// captured (PowerShell $(), cmd for /f, the bat), the printed cd line just
// sits at the prompt. A console stdout means nothing is capturing it, which
// is exactly that case. POSIX shells use eval wrappers, so no hint there.
func warnUnwrappedCd(cmd *cobra.Command) {
	if runtimeGOOS != "windows" {
		return
	}
	if !stdoutIsConsole() {
		return
	}
	fmt.Fprintln(cmd.ErrOrStderr(),
		`note: the cd line above was printed but no wrapper is eval-ing it; use the PowerShell cx function, or run "cx.bat <alias>" in cmd`)
}

// stdoutIsConsole is a variable so tests can exercise the hint without a
// real Windows console (mirrors the stdinIsTTY pattern).
var stdoutIsConsole = stdoutIsConsoleDefault

// stdinIsTerminal reports whether stdin is a real interactive console. When
// it is not, the survey picker cannot read keypresses and the alias argument
// is required instead.
//
// os.Stdin's ModeCharDevice check alone is not enough on Windows: when cmd.exe
// runs the wrapper's for /f pipe, conhost still reports the stdin handle as a
// character device, so the picker starts and then misbehaves. The reliable
// check on Windows is whether GetConsoleMode succeeds on the handle — it
// fails for pipes and redirected files regardless of what the mode bits say.
func stdinIsTerminal() bool {
	if !stdinIsConsole() {
		return false
	}
	info, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

// stdinIsTTY is a variable so tests can exercise the interactive path without
// a real terminal.
var stdinIsTTY = stdinIsTerminal

// lookupEntry resolves an alias name to its entry. Duplicate names resolve to
// the first match in sorted order so the result is deterministic.
func lookupEntry(dirs []DirEntry, name string) (DirEntry, error) {
	for _, entry := range sortedDirs(dirs) {
		if entry.Name == name {
			return entry, nil
		}
	}
	return DirEntry{}, fmt.Errorf("no directory alias named %q (see \"cx list\")", name)
}

// selectDir is a variable so tests can bypass the interactive prompt.
// It returns the selected index, which keeps duplicate names unambiguous.
var selectDir = picker.SelectDir

// selectEntry picks an entry through the survey-based fuzzy list.
// survey renders prompts on stderr, so stdout stays pure cd output.
func selectEntry(dirs []DirEntry) (DirEntry, error) {
	sorted := sortedDirs(dirs)
	labels := optionLabels(sorted)

	index, err := selectDir(labels)
	if err != nil {
		return DirEntry{}, err
	}
	// The index refers to the sorted option list the picker was given, so
	// duplicate names resolve to the exact entry the user highlighted.
	if index < 0 || index >= len(sorted) {
		return DirEntry{}, errors.New("selected index is out of range")
	}
	return sorted[index], nil
}

// optionLabels renders one label per entry. Duplicate names get the path
// appended so the user can tell the entries apart; unique names stay bare.
func optionLabels(dirs []DirEntry) []string {
	counts := make(map[string]int, len(dirs))
	for _, dir := range dirs {
		counts[dir.Name]++
	}

	labels := make([]string, 0, len(dirs))
	for _, dir := range dirs {
		if counts[dir.Name] > 1 {
			labels = append(labels, dir.Name+"  ("+dir.Path+")")
			continue
		}
		labels = append(labels, dir.Name)
	}
	return labels
}

// shellQuoteReplacer escapes characters that are special inside double quotes.
var shellQuoteReplacer = strings.NewReplacer(
	`\`, `\\`,
	`"`, `\"`,
	`$`, `\$`,
	"`", "\\`",
	"\n", " ",
	"\r", " ",
)

// formatCdLine renders a cd command with double quotes so paths containing
// spaces work. Shell-special characters are escaped for eval. Newlines cannot
// survive a single command line, so they are replaced with spaces here as a
// defensive measure; normalizeDir already rejects them.
func formatCdLine(dir string) string {
	return `cd "` + shellQuoteReplacer.Replace(dir) + `"`
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	// cobra writes help, version and usage to this writer; stderr keeps the
	// cx wrapper's eval limited to the cd lines on stdout.
	rootCmd.SetOut(os.Stderr)
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
