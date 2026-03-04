package cmd

import (
	"context"
	"fmt"
	"strings"

	graphql "github.com/hasura/go-graphql-client"
	"github.com/spf13/cobra"
	"github.com/vitorfhc/cgql/internal/output"
)

var findingsCmd = &cobra.Command{
	Use:   "findings",
	Short: "Manage findings",
}

var (
	findingReporter    string
	findingFirst       int
	findingOrderBy     string
	findingOrder       string
	findingTitle       string
	findingDescription string
	findingDedupeKey   string
)

var findingsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List findings",
	Long: `List findings captured by Caido.

Examples:
  cgql findings list
  cgql findings list --reporter "my-scanner"
  cgql findings list --first 50 --order-by CREATED_AT --order DESC`,
	RunE: runFindingsList,
}

var findingsGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get a specific finding by ID",
	Args:  cobra.ExactArgs(1),
	RunE:  runFindingsGet,
}

var findingsCreateCmd = &cobra.Command{
	Use:   "create --request-id <id> --title <title> --reporter <reporter>",
	Short: "Create a new finding",
	Long: `Create a finding associated with a request.

Examples:
  cgql findings create --request-id 1 --title "XSS Found" --reporter "manual"
  cgql findings create --request-id 1 --title "SQLi" --reporter "scanner" --description "Error-based"`,
	RunE: runFindingsCreate,
}

var findingsDeleteCmd = &cobra.Command{
	Use:   "delete <ids...>",
	Short: "Delete findings by IDs or reporter",
	Long: `Delete findings by their IDs or by reporter name.

Examples:
  cgql findings delete 1 2 3
  cgql findings delete --reporter "scanner"`,
	RunE: runFindingsDelete,
}

var findingsUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update a finding",
	Long: `Update a finding's title or description.

Examples:
  cgql findings update 1 --title "Updated Title"`,
	Args: cobra.ExactArgs(1),
	RunE: runFindingsUpdate,
}

var (
	findingRequestID string
)

func init() {
	findingsListCmd.Flags().StringVar(&findingReporter, "reporter", "", "Filter by reporter")
	findingsListCmd.Flags().IntVar(&findingFirst, "first", 20, "Number of findings to return")
	findingsListCmd.Flags().StringVar(&findingOrderBy, "order-by", "ID", "Order by (ID, TITLE, REPORTER, HOST, PATH, CREATED_AT)")
	findingsListCmd.Flags().StringVar(&findingOrder, "order", "DESC", "Order direction (ASC, DESC)")

	findingsCreateCmd.Flags().StringVar(&findingRequestID, "request-id", "", "Request ID to associate with")
	findingsCreateCmd.Flags().StringVar(&findingTitle, "title", "", "Finding title")
	findingsCreateCmd.Flags().StringVar(&findingReporter, "reporter", "", "Reporter name")
	findingsCreateCmd.Flags().StringVar(&findingDescription, "description", "", "Finding description")
	findingsCreateCmd.Flags().StringVar(&findingDedupeKey, "dedupe-key", "", "Deduplication key")
	_ = findingsCreateCmd.MarkFlagRequired("request-id")
	_ = findingsCreateCmd.MarkFlagRequired("title")
	_ = findingsCreateCmd.MarkFlagRequired("reporter")

	findingsDeleteCmd.Flags().StringVar(&findingReporter, "reporter", "", "Delete all findings by reporter")

	findingsUpdateCmd.Flags().StringVar(&findingTitle, "title", "", "New title")
	findingsUpdateCmd.Flags().StringVar(&findingDescription, "description", "", "New description")

	findingsCmd.AddCommand(findingsListCmd)
	findingsCmd.AddCommand(findingsGetCmd)
	findingsCmd.AddCommand(findingsCreateCmd)
	findingsCmd.AddCommand(findingsDeleteCmd)
	findingsCmd.AddCommand(findingsUpdateCmd)
	rootCmd.AddCommand(findingsCmd)
}

func runFindingsList(_ *cobra.Command, _ []string) error {
	c, err := newClient()
	if err != nil {
		return err
	}

	type Finding struct {
		ID          string  `json:"id"`
		Title       string  `json:"title"`
		Host        string  `json:"host"`
		Path        string  `json:"path"`
		Reporter    string  `json:"reporter"`
		Description *string `json:"description"`
		DedupeKey   *string `json:"dedupe_key" graphql:"dedupeKey"`
		CreatedAt   int64   `json:"created_at"`
	}

	var query struct {
		Findings struct {
			Count struct {
				Value int
			}
			Nodes []Finding
		} `graphql:"findings(first: $first, filter: $filter, order: $order)"`
	}

	type FilterClauseFindingInput struct {
		Reporter *string `json:"reporter,omitempty"`
	}

	type FindingOrderInput struct {
		By       string `json:"by"`
		Ordering string `json:"ordering"`
	}

	variables := map[string]any{
		"first": findingFirst,
		"order": FindingOrderInput{By: findingOrderBy, Ordering: findingOrder},
	}

	if findingReporter != "" {
		variables["filter"] = FilterClauseFindingInput{Reporter: &findingReporter}
	} else {
		variables["filter"] = (*FilterClauseFindingInput)(nil)
	}

	if err := c.Query(context.Background(), &query, variables); err != nil {
		return err
	}

	if isJSON() {
		return output.JSON(query.Findings.Nodes)
	}

	t := output.NewTable()
	t.Header("ID", "TITLE", "HOST", "PATH", "REPORTER")
	for _, f := range query.Findings.Nodes {
		t.Row(f.ID, truncate(f.Title, 40), f.Host, truncate(f.Path, 40), f.Reporter)
	}
	t.Flush()

	fmt.Fprintf(rootCmd.OutOrStdout(), "\nTotal: %d\n", query.Findings.Count.Value)
	return nil
}

func runFindingsGet(_ *cobra.Command, args []string) error {
	c, err := newClient()
	if err != nil {
		return err
	}

	type Finding struct {
		ID          string  `json:"id"`
		Title       string  `json:"title"`
		Host        string  `json:"host"`
		Path        string  `json:"path"`
		Reporter    string  `json:"reporter"`
		Description *string `json:"description"`
		DedupeKey   *string `json:"dedupe_key" graphql:"dedupeKey"`
		Hidden      bool    `json:"hidden"`
		CreatedAt   int64   `json:"created_at"`
		Request     struct {
			ID     string `json:"id"`
			Method string `json:"method"`
			Host   string `json:"host"`
			Path   string `json:"path"`
		} `json:"request"`
	}

	var query struct {
		Finding *Finding `graphql:"finding(id: $id)"`
	}

	variables := map[string]any{
		"id": graphql.ID(args[0]),
	}

	if err := c.Query(context.Background(), &query, variables); err != nil {
		return err
	}

	if query.Finding == nil {
		return fmt.Errorf("finding %s not found", args[0])
	}

	if isJSON() {
		return output.JSON(query.Finding)
	}

	f := query.Finding
	fmt.Printf("ID:          %s\n", f.ID)
	fmt.Printf("Title:       %s\n", f.Title)
	fmt.Printf("Host:        %s\n", f.Host)
	fmt.Printf("Path:        %s\n", f.Path)
	fmt.Printf("Reporter:    %s\n", f.Reporter)
	fmt.Printf("Hidden:      %v\n", f.Hidden)
	fmt.Printf("Created:     %d\n", f.CreatedAt)
	if f.Description != nil {
		fmt.Printf("Description: %s\n", *f.Description)
	}
	if f.DedupeKey != nil {
		fmt.Printf("Dedupe Key:  %s\n", *f.DedupeKey)
	}
	fmt.Printf("\nRequest: %s %s %s%s (ID: %s)\n", f.Request.Method, f.Request.Host, f.Request.Path, "", f.Request.ID)

	return nil
}

func runFindingsCreate(_ *cobra.Command, _ []string) error {
	c, err := newClient()
	if err != nil {
		return err
	}

	type CreateFindingInput struct {
		Title       string  `json:"title"`
		Reporter    string  `json:"reporter"`
		Description *string `json:"description,omitempty"`
		DedupeKey   *string `json:"dedupeKey,omitempty"`
	}

	input := CreateFindingInput{
		Title:    findingTitle,
		Reporter: findingReporter,
	}
	if findingDescription != "" {
		input.Description = &findingDescription
	}
	if findingDedupeKey != "" {
		input.DedupeKey = &findingDedupeKey
	}

	var mutation struct {
		CreateFinding struct {
			Finding *struct {
				ID string `json:"id"`
			} `json:"finding"`
			Error *struct {
				OtherUserError struct {
					Code string
				} `graphql:"... on OtherUserError"`
			} `json:"error"`
		} `graphql:"createFinding(requestId: $requestId, input: $input)"`
	}

	variables := map[string]any{
		"requestId": graphql.ID(findingRequestID),
		"input":     input,
	}

	if err := c.Mutate(context.Background(), &mutation, variables); err != nil {
		return err
	}

	if mutation.CreateFinding.Finding != nil {
		fmt.Printf("Finding created: %s\n", mutation.CreateFinding.Finding.ID)
	} else {
		return fmt.Errorf("failed to create finding")
	}

	return nil
}

func runFindingsDelete(_ *cobra.Command, args []string) error {
	c, err := newClient()
	if err != nil {
		return err
	}

	type DeleteFindingsInput struct {
		IDs      []string `json:"ids,omitempty"`
		Reporter *string  `json:"reporter,omitempty"`
	}

	var input DeleteFindingsInput
	if findingReporter != "" {
		input.Reporter = &findingReporter
	} else if len(args) > 0 {
		input.IDs = args
	} else {
		return fmt.Errorf("provide finding IDs or --reporter flag")
	}

	var mutation struct {
		DeleteFindings struct {
			DeletedIDs []string `json:"deleted_ids" graphql:"deletedIds"`
		} `graphql:"deleteFindings(input: $input)"`
	}

	variables := map[string]any{
		"input": input,
	}

	if err := c.Mutate(context.Background(), &mutation, variables); err != nil {
		return err
	}

	fmt.Printf("Deleted %d finding(s): %s\n", len(mutation.DeleteFindings.DeletedIDs), strings.Join(mutation.DeleteFindings.DeletedIDs, ", "))
	return nil
}

func runFindingsUpdate(_ *cobra.Command, args []string) error {
	c, err := newClient()
	if err != nil {
		return err
	}

	type UpdateFindingInput struct {
		Title       *string `json:"title,omitempty"`
		Description *string `json:"description,omitempty"`
	}

	input := UpdateFindingInput{}
	if findingTitle != "" {
		input.Title = &findingTitle
	}
	if findingDescription != "" {
		input.Description = &findingDescription
	}

	var mutation struct {
		UpdateFinding struct {
			Finding *struct {
				ID string `json:"id"`
			} `json:"finding"`
		} `graphql:"updateFinding(id: $id, input: $input)"`
	}

	variables := map[string]any{
		"id":    graphql.ID(args[0]),
		"input": input,
	}

	if err := c.Mutate(context.Background(), &mutation, variables); err != nil {
		return err
	}

	if mutation.UpdateFinding.Finding != nil {
		fmt.Printf("Finding updated: %s\n", mutation.UpdateFinding.Finding.ID)
	} else {
		return fmt.Errorf("failed to update finding")
	}

	return nil
}
