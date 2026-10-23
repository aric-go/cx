package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Interactively add directory aliases to $HOME/gopath.yaml",
	Long: `Interactively enter alias -> directory pairs.

Enter the alias first, then the directory. An empty alias (just Enter)
finishes the loop. Existing aliases are kept unless --overwrite is given.`,
	Args: cobra.NoArgs,
	RunE: runInit,
}

func init() {
	initCmd.Flags().Bool("overwrite", false, "overwrite an existing alias with the new directory")
	rootCmd.AddCommand(initCmd)
}

func runInit(cmd *cobra.Command, _ []string) error {
	overwrite, err := cmd.Flags().GetBool("overwrite")
	if err != nil {
		return err
	}

	paths, err := LoadPaths()
	if err != nil {
		return err
	}

	errOut := cmd.ErrOrStderr()
	reader := bufio.NewReader(cmd.InOrStdin())

	fmt.Fprintln(errOut, "Enter alias and directory, empty alias to finish.")
	added := 0
	for {
		alias, err := prompt(reader, errOut, "Alias: ")
		if err != nil {
			return err
		}
		if alias == "" {
			break
		}
		key := normalizeAlias(alias)
		if !validAlias(key) {
			fmt.Fprintf(errOut, "invalid alias %q: use letters, digits, '-' or '_' (no dots or spaces)\n", alias)
			continue
		}
		if _, exists := paths[key]; exists && !overwrite {
			fmt.Fprintf(errOut, "alias %q already exists, use --overwrite to replace it\n", key)
			continue
		}

		dirInput, err := prompt(reader, errOut, "Directory: ")
		if err != nil {
			return err
		}
		dir, err := normalizeDir(dirInput)
		if err != nil {
			fmt.Fprintf(errOut, "invalid directory: %v\n", err)
			continue
		}

		paths[key] = dir
		added++
		fmt.Fprintf(errOut, "added %s -> %s\n", key, dir)
	}

	if added == 0 {
		fmt.Fprintln(errOut, "nothing to save")
		return nil
	}
	if err := SavePaths(paths); err != nil {
		return err
	}
	configPath, _ := ConfigPath()
	fmt.Fprintf(errOut, "saved %d alias(es) to %s\n", added, configPath)
	return nil
}

// prompt writes label to stderr and reads one trimmed line from reader.
// EOF without trailing newline is accepted as normal input.
func prompt(reader *bufio.Reader, errOut io.Writer, label string) (string, error) {
	fmt.Fprint(errOut, label)
	line, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("read input: %w", err)
	}
	return strings.TrimSpace(line), nil
}
