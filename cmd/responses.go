package cmd

import (
	"context"
	"fmt"

	graphql "github.com/hasura/go-graphql-client"
	"github.com/spf13/cobra"
	"github.com/vitorfhc/cgql/internal/output"
)

var responsesCmd = &cobra.Command{
	Use:     "responses",
	Aliases: []string{"resp"},
	Short:   "Manage responses",
}

var responsesGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get a specific response by ID",
	Args:  cobra.ExactArgs(1),
	RunE:  runResponsesGet,
}

func init() {
	responsesCmd.AddCommand(responsesGetCmd)
	rootCmd.AddCommand(responsesCmd)
}

func runResponsesGet(_ *cobra.Command, args []string) error {
	c, err := newClient()
	if err != nil {
		return err
	}

	type Response struct {
		ID            string `json:"id"`
		StatusCode    int    `json:"status_code"`
		Length        int    `json:"length"`
		Raw           string `json:"raw"`
		RoundtripTime int    `json:"roundtrip_time"`
		Alteration    string `json:"alteration"`
		CreatedAt     int64  `json:"created_at"`
		Edited        bool   `json:"edited"`
	}

	var query struct {
		Response *Response `graphql:"response(id: $id)"`
	}

	variables := map[string]any{
		"id": graphql.ID(args[0]),
	}

	if err := c.Query(context.Background(), &query, variables); err != nil {
		return err
	}

	if query.Response == nil {
		return fmt.Errorf("response %s not found", args[0])
	}

	if isJSON() {
		return output.JSON(query.Response)
	}

	r := query.Response
	fmt.Printf("ID:         %s\n", r.ID)
	fmt.Printf("Status:     %d\n", r.StatusCode)
	fmt.Printf("Length:     %d\n", r.Length)
	fmt.Printf("RTT:        %dms\n", r.RoundtripTime)
	fmt.Printf("Alteration: %s\n", r.Alteration)
	fmt.Printf("Edited:     %v\n", r.Edited)
	fmt.Printf("Created:    %d\n", r.CreatedAt)
	fmt.Printf("\n--- Raw Response ---\n%s\n", r.Raw)

	return nil
}
