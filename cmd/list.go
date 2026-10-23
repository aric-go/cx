package cmd

import (
	"fmt"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all directory aliases sorted by alias",
	Args:  cobra.NoArgs,
	RunE:  runList,
}

func init() {
	rootCmd.AddCommand(listCmd)
}

func runList(cmd *cobra.Command, _ []string) error {
	paths, err := LoadPaths()
	if err != nil {
		return err
	}

	out := cmd.OutOrStdout()
	if len(paths) == 0 {
		configPath, _ := ConfigPath()
		fmt.Fprintf(cmd.ErrOrStderr(), "no aliases configured in %s, run \"cx init\" first\n", configPath)
		return nil
	}

	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "ALIAS\tDIRECTORY")
	for _, key := range sortedAliases(paths) {
		fmt.Fprintf(w, "%s\t%s\n", key, paths[key])
	}
	return w.Flush()
}
