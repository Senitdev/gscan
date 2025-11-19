package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "gscan",
	Short: "A tool to scan for secrets in files and git repositories",
}

func Execute() error {
	return rootCmd.Execute()
}
