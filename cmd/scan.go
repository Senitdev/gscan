package cmd

import (
	"gscan/internal/scanner"

	"github.com/spf13/cobra"
)

var jsonOutput bool
var history bool

func init() {
	scanCmd.Flags().BoolVar(&jsonOutput, "json", false, "Output in JSON format")
	scanCmd.Flags().BoolVar(&history, "history", false, "Scan Git history")

	rootCmd.AddCommand(scanCmd)
}

var scanCmd = &cobra.Command{
	Use:   "scan",
	Short: "Scan the repository for secrets",
	RunE: func(cmd *cobra.Command, args []string) error {
		results, err := scanner.ScanRepo(".", history)
		if err != nil {
			return err
		}

		if jsonOutput {
			return scanner.PrintJSON(results)
		}

		scanner.PrintResults(results)
		return nil
	},
}
