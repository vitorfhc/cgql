package cmd

import (
	"context"
	"fmt"
	"strconv"

	graphql "github.com/hasura/go-graphql-client"
	"github.com/spf13/cobra"
	"github.com/vitorfhc/cgql/internal/output"
)

var requestsCmd = &cobra.Command{
	Use:     "requests",
	Aliases: []string{"req"},
	Short:   "Manage intercepted requests",
}

var (
	reqFilter  string
	reqFirst   int
	reqOrderBy string
	reqOrder   string
	reqScopeID string
)

var requestsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List intercepted requests",
	Long: `List requests captured by Caido. Supports filtering with HTTPQL.

Examples:
  cgql requests list
  cgql requests list --filter "req.host = example.com"
  cgql requests list --first 10 --order-by HOST --order ASC`,
	RunE: runRequestsList,
}

var requestsGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get a specific request by ID",
	Args:  cobra.ExactArgs(1),
	RunE:  runRequestsGet,
}

var requestsDeleteCmd = &cobra.Command{
	Use:   "delete [flags]",
	Short: "Delete intercepted requests",
	Long: `Delete intercepted requests matching a filter.

Examples:
  cgql requests delete --filter "req.host = example.com"
  cgql requests delete --scope-id <scope-id>`,
	RunE: runRequestsDelete,
}

func init() {
	requestsListCmd.Flags().StringVar(&reqFilter, "filter", "", "HTTPQL filter expression")
	requestsListCmd.Flags().IntVar(&reqFirst, "first", 20, "Number of requests to return")
	requestsListCmd.Flags().StringVar(&reqOrderBy, "order-by", "ID", "Order by field (ID, HOST, METHOD, PATH, CREATED_AT, RESP_STATUS_CODE, RESP_LENGTH)")
	requestsListCmd.Flags().StringVar(&reqOrder, "order", "DESC", "Order direction (ASC, DESC)")
	requestsListCmd.Flags().StringVar(&reqScopeID, "scope-id", "", "Scope ID to filter by")

	requestsDeleteCmd.Flags().StringVar(&reqFilter, "filter", "", "HTTPQL filter expression")
	requestsDeleteCmd.Flags().StringVar(&reqScopeID, "scope-id", "", "Scope ID to filter by")

	requestsCmd.AddCommand(requestsListCmd)
	requestsCmd.AddCommand(requestsGetCmd)
	requestsCmd.AddCommand(requestsDeleteCmd)
	rootCmd.AddCommand(requestsCmd)
}

func runRequestsList(_ *cobra.Command, _ []string) error {
	c, err := newClient()
	if err != nil {
		return err
	}

	type Request struct {
		ID            string `json:"id"`
		Host          string `json:"host"`
		Method        string `json:"method"`
		Path          string `json:"path"`
		Query         string `json:"query"`
		FileExtension *string `json:"file_extension"`
		IsTls         bool   `json:"is_tls"`
		Length        int    `json:"length"`
		CreatedAt     int64  `json:"created_at"`
		Source        string `json:"source"`
		Response      *struct {
			StatusCode    int `json:"status_code"`
			Length        int `json:"length"`
			RoundtripTime int `json:"roundtrip_time"`
		} `json:"response"`
	}

	var query struct {
		Requests struct {
			Count struct {
				Value int
			}
			Nodes []Request
		} `graphql:"requests(first: $first, filter: $filter, order: $order, scopeId: $scopeId)"`
	}

	variables := map[string]any{
		"first": reqFirst,
	}

	if reqFilter != "" {
		f := HTTPQL(reqFilter)
		variables["filter"] = &f
	} else {
		variables["filter"] = (*HTTPQL)(nil)
	}

	if reqScopeID != "" {
		id := graphql.ID(reqScopeID)
		variables["scopeId"] = &id
	} else {
		variables["scopeId"] = (*graphql.ID)(nil)
	}

	type RequestResponseOrderInput struct {
		By       string `json:"by"`
		Ordering string `json:"ordering"`
	}
	variables["order"] = RequestResponseOrderInput{By: reqOrderBy, Ordering: reqOrder}

	if err := c.Query(context.Background(), &query, variables); err != nil {
		return err
	}

	if isJSON() {
		return output.JSON(query.Requests.Nodes)
	}

	t := output.NewTable()
	t.Header("ID", "METHOD", "HOST", "PATH", "STATUS", "LENGTH", "SOURCE")
	for _, r := range query.Requests.Nodes {
		status := "-"
		length := "-"
		if r.Response != nil {
			status = strconv.Itoa(r.Response.StatusCode)
			length = strconv.Itoa(r.Response.Length)
		}
		t.Row(r.ID, r.Method, r.Host, truncate(r.Path, 50), status, length, r.Source)
	}
	t.Flush()

	fmt.Fprintf(rootCmd.OutOrStdout(), "\nTotal: %d\n", query.Requests.Count.Value)
	return nil
}

func runRequestsGet(_ *cobra.Command, args []string) error {
	c, err := newClient()
	if err != nil {
		return err
	}

	type Request struct {
		ID            string `json:"id"`
		Host          string `json:"host"`
		Method        string `json:"method"`
		Path          string `json:"path"`
		Query         string `json:"query"`
		FileExtension *string `json:"file_extension"`
		IsTls         bool   `json:"is_tls"`
		Length        int    `json:"length"`
		Raw           string `json:"raw"`
		CreatedAt     int64  `json:"created_at"`
		Source        string `json:"source"`
		Alteration    string `json:"alteration"`
		Response      *struct {
			ID            string `json:"id"`
			StatusCode    int    `json:"status_code"`
			Length        int    `json:"length"`
			Raw           string `json:"raw"`
			RoundtripTime int    `json:"roundtrip_time"`
			CreatedAt     int64  `json:"created_at"`
		} `json:"response"`
	}

	var query struct {
		Request *Request `graphql:"request(id: $id)"`
	}

	variables := map[string]any{
		"id": graphql.ID(args[0]),
	}

	if err := c.Query(context.Background(), &query, variables); err != nil {
		return err
	}

	if query.Request == nil {
		return fmt.Errorf("request %s not found", args[0])
	}

	if isJSON() {
		return output.JSON(query.Request)
	}

	r := query.Request
	fmt.Printf("ID:         %s\n", r.ID)
	fmt.Printf("Method:     %s\n", r.Method)
	fmt.Printf("Host:       %s\n", r.Host)
	fmt.Printf("Path:       %s\n", r.Path)
	fmt.Printf("Query:      %s\n", r.Query)
	fmt.Printf("TLS:        %v\n", r.IsTls)
	fmt.Printf("Length:     %d\n", r.Length)
	fmt.Printf("Source:     %s\n", r.Source)
	fmt.Printf("Alteration: %s\n", r.Alteration)
	fmt.Printf("Created:    %d\n", r.CreatedAt)

	if r.Response != nil {
		fmt.Printf("\n--- Response ---\n")
		fmt.Printf("Status:     %d\n", r.Response.StatusCode)
		fmt.Printf("Length:     %d\n", r.Response.Length)
		fmt.Printf("RTT:        %dms\n", r.Response.RoundtripTime)
	}

	fmt.Printf("\n--- Raw Request ---\n%s\n", r.Raw)
	if r.Response != nil {
		fmt.Printf("\n--- Raw Response ---\n%s\n", r.Response.Raw)
	}

	return nil
}

func runRequestsDelete(_ *cobra.Command, _ []string) error {
	c, err := newClient()
	if err != nil {
		return err
	}

	var mutation struct {
		DeleteInterceptEntries struct {
			Task *struct {
				ID              string   `json:"id"`
				DeletedEntryIDs []string `json:"deleted_entry_ids" graphql:"deletedEntryIds"`
			} `json:"task"`
			UserError *struct {
				OtherUserError struct {
					Code string
				} `graphql:"... on OtherUserError"`
			} `json:"user_error" graphql:"userError"`
		} `graphql:"deleteInterceptEntries(filter: $filter, scopeId: $scopeId)"`
	}

	variables := map[string]any{}

	if reqFilter != "" {
		f := HTTPQL(reqFilter)
		variables["filter"] = &f
	} else {
		variables["filter"] = (*HTTPQL)(nil)
	}

	if reqScopeID != "" {
		id := graphql.ID(reqScopeID)
		variables["scopeId"] = &id
	} else {
		variables["scopeId"] = (*graphql.ID)(nil)
	}

	if err := c.Mutate(context.Background(), &mutation, variables); err != nil {
		return err
	}

	fmt.Println("Delete task started successfully.")
	return nil
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}
