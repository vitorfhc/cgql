package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/vitorfhc/cgql/internal/logging"
)

var (
	outputFormat string
)

var rootCmd = &cobra.Command{
	Use:   "cgql",
	Short: "CLI for Caido GraphQL API",
	Long: `cgql (CaidoGQL) is a CLI tool for interacting with the Caido HTTP proxy
via its GraphQL API. Built for bug bounty hunters and security researchers.

Get started by configuring your Caido instance:
  cgql configure --url http://localhost:8080 --token <your-token>

Then test your connection:
  cgql auth test`,
	SilenceUsage:  true,
	SilenceErrors: true,
}

func Execute() {
	if err := logging.Setup(); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to setup logging: %v\n", err)
	}
	defer logging.Close()

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&outputFormat, "output", "o", "table", "Output format (table, json)")
}
