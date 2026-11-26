package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"nuvora/version"
)

func init() {
	rootCmd.AddCommand(versionCmd)
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number",
	Run: func(_ *cobra.Command, _ []string) {
		fmt.Println("NUVORA v" + version.Version + "/" + version.CommitSHA)
	},
}
