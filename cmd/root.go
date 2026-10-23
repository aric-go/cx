package cmd

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"cx/internal/config"
	"cx/internal/picker"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands.
// Running bare `cx` opens the interactive directory picker and prints the
// cd line for the selection.
var rootCmd = &cobra.Command{
	Use:     "cx",
	Short:   "Cd to any path.",
	Version: "1.0.0",
	Long: `Pick a directory alias interactively and print its cd command.

Run bare "cx" (usually as the ":cx" shell function documented in the README)
to filter the configured directories and jump to one.`,
	Example: `  cx            # pick a directory, print cd "path"
  cx -d         # print the chosen path to stderr only
  cx list       # show all entries
  cx init       # create the config file with an example entry`,
	Args: cobra.NoArgs,
	// A bad invocation is a usage error; the wrapper evals stdout, so cobra's
	// usage dump must not land there.
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, _ []string) error {
		return runJump(cmd)
	},
}

func init() {
	config.InitConfig()
	rootCmd.Flags().BoolP("version", "v", false, "show version")
	rootCmd.Flags().BoolP("dry-run", "d", false, "print the chosen path to stderr instead of a cd command")
	rootCmd.Flags().BoolP("exists", "e", false, "verify the chosen directory exists before printing")
}

// runJump is the interactive entry point: pick a name, then print its cd line.
func runJump(cmd *cobra.Command) error {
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

	name, err := selectName(dirs)
	if err != nil {
		// Ctrl-C / ESC in the picker: exit quietly with no output.
		if errors.Is(err, picker.ErrAborted) {
			return nil
		}
		return err
	}

	raw, ok := findDir(dirs, name)
	if !ok {
		return fmt.Errorf("unknown name %q", name)
	}
	dir, err := normalizeDir(raw)
	if err != nil {
		return fmt.Errorf("name %q: %w", name, err)
	}

	if checkExists {
		info, err := os.Stat(dir)
		if err != nil {
			return fmt.Errorf("name %q: %s does not exist", name, dir)
		}
		if !info.IsDir() {
			return fmt.Errorf("name %q: %s is not a directory", name, dir)
		}
	}

	// --dry-run must not pollute stdout: the wrapper evals stdout, so a bare
	// path there would be executed as a command. The path goes to stderr.
	if dryRun {
		fmt.Fprintln(cmd.ErrOrStderr(), dir)
		return nil
	}

	fmt.Fprintln(cmd.OutOrStdout(), formatCdLine(dir))
	return nil
}

// selectDir is a variable so tests can bypass the interactive prompt.
var selectDir = picker.SelectDir

// selectName picks a directory through the survey-based fuzzy list.
// survey renders prompts on stderr, so stdout stays pure cd output.
func selectName(dirs []DirEntry) (string, error) {
	sorted := sortedDirs(dirs)
	names := make([]string, 0, len(sorted))
	for _, dir := range sorted {
		names = append(names, dir.Name)
	}
	return selectDir(names)
}

// shellQuoteReplacer escapes characters that are special inside double quotes.
var shellQuoteReplacer = strings.NewReplacer(
	`\`, `\\`,
	`"`, `\"`,
	`$`, `\$`,
	"`", "\\`",
)

// formatCdLine renders a cd command with double quotes so paths containing
// spaces work. Shell-special characters are escaped for eval.
func formatCdLine(dir string) string {
	return `cd "` + shellQuoteReplacer.Replace(dir) + `"`
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
