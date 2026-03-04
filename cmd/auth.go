package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/vitorfhc/cgql/internal/client"
	"github.com/vitorfhc/cgql/internal/config"
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Authentication commands",
}

var authTestCmd = &cobra.Command{
	Use:   "test",
	Short: "Test if the saved access token is valid",
	Long:  `Sends a query to the Caido GraphQL API to verify the access token works.`,
	RunE:  runAuthTest,
}

func init() {
	authCmd.AddCommand(authTestCmd)
	rootCmd.AddCommand(authCmd)
}

func runAuthTest(_ *cobra.Command, _ []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	c := client.New(cfg)

	var query struct {
		Viewer struct {
			CloudUser struct {
				ID string `graphql:"id"`
			} `graphql:"... on CloudUser"`
			GuestUser struct {
				ID string `graphql:"id"`
			} `graphql:"... on GuestUser"`
			ScriptUser struct {
				ID string `graphql:"id"`
			} `graphql:"... on ScriptUser"`
		} `graphql:"viewer"`
	}

	if err := c.Query(context.Background(), &query, nil); err != nil {
		return fmt.Errorf("authentication failed: %w", err)
	}

	id := query.Viewer.CloudUser.ID
	if id == "" {
		id = query.Viewer.GuestUser.ID
	}
	if id == "" {
		id = query.Viewer.ScriptUser.ID
	}

	fmt.Printf("Authentication successful. Viewer ID: %s\n", id)
	return nil
}
