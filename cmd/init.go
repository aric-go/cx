package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Create $HOME/.config/cx/config.yml with an example entry",
	Long: `Create $HOME/.config/cx/config.yml if it does not exist yet.

The new file contains one example entry:

  dirs:
    - name: github
      path: $HOME/github

An existing config file is left untouched. Edit it by hand to add or change
entries; environment variables such as $HOME or ${HOME} are expanded when an
entry is used.`,
	Args: cobra.NoArgs,
	RunE: runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)
}

func runInit(cmd *cobra.Command, _ []string) error {
	created, path, err := InitConfigFile()
	if err != nil {
		return err
	}

	errOut := cmd.ErrOrStderr()
	if !created {
		fmt.Fprintf(errOut, "%s already exists, leaving it unchanged\n", path)
		fmt.Fprintf(errOut, "edit it by hand to add or change entries\n")
		return nil
	}

	fmt.Fprintf(errOut, "created %s with an example entry:\n", path)
	fmt.Fprintf(errOut, "  github -> %s\n", defaultConfigEntry)
	fmt.Fprintf(errOut, "edit the file by hand to add or change entries\n")
	return nil
}
