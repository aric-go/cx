package cmd

import (
	"cx/utils"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "cx",
	Short: "Cd to any path.",
	Run: func(cmd *cobra.Command, args []string) {
		config := utils.ReadConfig()
		dirs := config.Dirs
		utils.BuildCommandList(dirs)
		fmt.Print("🌈 Welcome to cx!\n\n")
		_ = cmd.Help()
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
