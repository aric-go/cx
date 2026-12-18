package cmd

import (
	"fmt"
	"text/tabwriter"

	"cx/utils"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all directory aliases sorted by name",
	Args:  cobra.NoArgs,
	RunE:  runList,
}

func init() {
	rootCmd.AddCommand(listCmd)
}

func runList(cmd *cobra.Command, _ []string) error {
	dirs, err := utils.LoadDirs()
	if err != nil {
		return err
	}

	// list output is informational and never eval'd, so it goes to stderr to
	// keep stdout reserved for cd lines.
	out := cmd.ErrOrStderr()
	if len(dirs) == 0 {
		configPath, _ := utils.ConfigPath()
		fmt.Fprintf(out, "no directories configured in %s, run \"cx init\" first\n", configPath)
		return nil
	}

	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tDIRECTORY")
	for _, dir := range utils.SortedDirs(dirs) {
		// Show the path as it will be used: $VAR and ~ already expanded.
		display := dir.Path
		if resolved, err := utils.NormalizeDir(dir.Path); err == nil {
			display = resolved
		}
		fmt.Fprintf(w, "%s\t%s\n", dir.Name, display)
	}
	return w.Flush()
}
