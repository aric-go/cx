package cmd

import (
	"fmt"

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
		return nil
	}

	fmt.Fprintf(errOut, "created %s with an example entry:\n", path)
	fmt.Fprintf(errOut, "  github -> %s\n", defaultConfigEntry)
	fmt.Fprintf(errOut, "edit the file by hand to add or change entries\n")
	return nil
}
