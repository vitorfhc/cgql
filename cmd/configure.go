package cmd

import (
	"fmt"
	"os"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
	"github.com/vitorfhc/cgql/internal/config"
	"golang.org/x/term"
)

var (
	configURL   string
	configToken string
)

var configureCmd = &cobra.Command{
	Use:   "configure",
	Short: "Configure the Caido instance URL and access token",
	Long: `Configure the connection settings for your Caido instance.
Stores the URL and access token in ~/.cgql/config.json.

The token can be provided via:
  - The --token flag
  - Interactive prompt (if --token is omitted)
  - The CGQL_TOKEN environment variable`,
	RunE: runConfigure,
}

func init() {
	configureCmd.Flags().StringVar(&configURL, "url", "", "Caido instance URL (e.g., http://localhost:8080)")
	configureCmd.Flags().StringVar(&configToken, "token", "", "Caido access token")
	_ = configureCmd.MarkFlagRequired("url")
	rootCmd.AddCommand(configureCmd)
}

func runConfigure(_ *cobra.Command, _ []string) error {
	token := configToken

	if token == "" {
		token = os.Getenv("CGQL_TOKEN")
	}

	if token == "" {
		fmt.Print("Enter access token: ")
		raw, err := term.ReadPassword(int(syscall.Stdin))
		if err != nil {
			return fmt.Errorf("reading token: %w", err)
		}
		fmt.Println()
		token = strings.TrimSpace(string(raw))
	}

	if token == "" {
		return fmt.Errorf("access token is required")
	}

	url := strings.TrimRight(configURL, "/")

	cfg := &config.Config{
		URL:         url,
		AccessToken: token,
	}

	if err := config.Save(cfg); err != nil {
		return fmt.Errorf("saving config: %w", err)
	}

	fmt.Println("Configuration saved successfully.")
	return nil
}
