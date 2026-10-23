package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

var gotoCmd = &cobra.Command{
	Use:   "goto [alias...]",
	Short: "Print shell cd command(s) for one or more directory aliases",
	Long: `Print cd commands for directory aliases stored in $HOME/gopath.yaml.

The command never changes its own working directory; it prints
"cd \"path\"" lines instead. Wrap it in a shell function that evals the
output (see scripts/gopath.sh), because a child process cannot change the
calling shell's directory.

With no alias arguments, an interactive numbered selection is shown.`,
	Example: `  cx goto work
  cx goto -d work
  cx goto -e work blog
  cx goto`,
	// Zero args is valid: it enters interactive selection.
	Args: cobra.MinimumNArgs(0),
	RunE: runGoto,
}

func init() {
	gotoCmd.Flags().BoolP("dry-run", "d", false, "print only the target path(s), do not output cd commands")
	gotoCmd.Flags().BoolP("exists", "e", false, "verify that the target directories exist before printing")
	rootCmd.AddCommand(gotoCmd)
}

func runGoto(cmd *cobra.Command, args []string) error {
	dryRun, err := cmd.Flags().GetBool("dry-run")
	if err != nil {
		return err
	}
	checkExists, err := cmd.Flags().GetBool("exists")
	if err != nil {
		return err
	}

	paths, err := LoadPaths()
	if err != nil {
		return err
	}

	keys := args
	if len(keys) == 0 {
		key, err := selectAlias(cmd, paths)
		if err != nil {
			return err
		}
		keys = []string{key}
	}

	dirs, err := resolveDirs(paths, keys)
	if err != nil {
		return err
	}

	if checkExists {
		for i, dir := range dirs {
			info, err := os.Stat(dir)
			if err != nil {
				return fmt.Errorf("alias %q: %s does not exist", keys[i], dir)
			}
			if !info.IsDir() {
				return fmt.Errorf("alias %q: %s is not a directory", keys[i], dir)
			}
		}
	}

	out := cmd.OutOrStdout()
	// Multiple aliases intentionally emit multiple cd lines: the shell
	// executes them in order and simply ends up in the last directory.
	// This is not blocked; callers can rely on "last alias wins".
	for _, dir := range dirs {
		if dryRun {
			fmt.Fprintln(out, dir)
			continue
		}
		fmt.Fprintln(out, formatCdLine(dir))
	}
	return nil
}

// resolveDirs maps aliases to directories, preserving argument order.
// All unknown aliases are reported together before any output is produced.
func resolveDirs(paths map[string]string, keys []string) ([]string, error) {
	dirs := make([]string, 0, len(keys))
	var missing []string
	for _, key := range keys {
		alias := normalizeAlias(key)
		dir, ok := paths[alias]
		if !ok {
			missing = append(missing, key)
			continue
		}
		dirs = append(dirs, dir)
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("unknown alias(es): %s", strings.Join(missing, ", "))
	}
	return dirs, nil
}

// selectAlias shows a numbered list and reads a 1-based selection from stdin.
// Prompts and the list go to stderr so stdout stays pure cd output.
func selectAlias(cmd *cobra.Command, paths map[string]string) (string, error) {
	keys := sortedAliases(paths)
	if len(keys) == 0 {
		return "", errors.New(`no paths configured, run "cx init" first`)
	}

	errOut := cmd.ErrOrStderr()
	fmt.Fprintln(errOut, "Select a directory:")
	for i, key := range keys {
		fmt.Fprintf(errOut, "  %d) %s -> %s\n", i+1, key, paths[key])
	}
	fmt.Fprint(errOut, "Number: ")

	reader := bufio.NewReader(cmd.InOrStdin())
	line, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("read selection: %w", err)
	}

	input := strings.TrimSpace(line)
	index, convErr := strconv.Atoi(input)
	if convErr != nil || index < 1 || index > len(keys) {
		return "", fmt.Errorf("invalid selection %q: expected 1-%d", input, len(keys))
	}
	return keys[index-1], nil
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
