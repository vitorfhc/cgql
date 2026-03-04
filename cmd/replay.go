package cmd

import (
	"context"
	"fmt"

	graphql "github.com/hasura/go-graphql-client"
	"github.com/spf13/cobra"
	"github.com/vitorfhc/cgql/internal/output"
)

var replayCmd = &cobra.Command{
	Use:   "replay",
	Short: "Manage replay sessions",
}

var (
	replayFirst        int
	replayCollectionID string
	replaySourceID     string
	replayCollName string
)

var replayListCmd = &cobra.Command{
	Use:   "list",
	Short: "List replay sessions",
	RunE:  runReplayList,
}

var replayGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get a specific replay session by ID",
	Args:  cobra.ExactArgs(1),
	RunE:  runReplayGet,
}

var replayCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new replay session",
	Long: `Create a replay session, optionally from an existing request.

Examples:
  cgql replay create
  cgql replay create --source-id 1
  cgql replay create --collection-id <collection-id>`,
	RunE: runReplayCreate,
}

var replayDeleteCmd = &cobra.Command{
	Use:   "delete <ids...>",
	Short: "Delete replay sessions",
	Args:  cobra.MinimumNArgs(1),
	RunE:  runReplayDelete,
}

var replayRenameCmd = &cobra.Command{
	Use:   "rename <id> <name>",
	Short: "Rename a replay session",
	Args:  cobra.ExactArgs(2),
	RunE:  runReplayRename,
}

// Collections subcommand
var replayCollCmd = &cobra.Command{
	Use:   "collections",
	Short: "Manage replay session collections",
}

var replayCollListCmd = &cobra.Command{
	Use:   "list",
	Short: "List replay session collections",
	RunE:  runReplayCollList,
}

var replayCollCreateCmd = &cobra.Command{
	Use:   "create --name <name>",
	Short: "Create a new collection",
	RunE:  runReplayCollCreate,
}

var replayCollDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete a collection",
	Args:  cobra.ExactArgs(1),
	RunE:  runReplayCollDelete,
}

func init() {
	replayListCmd.Flags().IntVar(&replayFirst, "first", 20, "Number of sessions to return")

	replayCreateCmd.Flags().StringVar(&replayCollectionID, "collection-id", "", "Collection ID")
	replayCreateCmd.Flags().StringVar(&replaySourceID, "source-id", "", "Source request ID")

	replayCollCreateCmd.Flags().StringVar(&replayCollName, "name", "", "Collection name")
	_ = replayCollCreateCmd.MarkFlagRequired("name")

	replayCollCmd.AddCommand(replayCollListCmd)
	replayCollCmd.AddCommand(replayCollCreateCmd)
	replayCollCmd.AddCommand(replayCollDeleteCmd)

	replayCmd.AddCommand(replayListCmd)
	replayCmd.AddCommand(replayGetCmd)
	replayCmd.AddCommand(replayCreateCmd)
	replayCmd.AddCommand(replayDeleteCmd)
	replayCmd.AddCommand(replayRenameCmd)
	replayCmd.AddCommand(replayCollCmd)
	rootCmd.AddCommand(replayCmd)
}

func runReplayList(_ *cobra.Command, _ []string) error {
	c, err := newClient()
	if err != nil {
		return err
	}

	type ReplaySession struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		Collection struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"collection"`
		ActiveEntry *struct {
			ID string `json:"id"`
		} `json:"active_entry" graphql:"activeEntry"`
	}

	var query struct {
		ReplaySessions struct {
			Count struct {
				Value int
			}
			Nodes []ReplaySession
		} `graphql:"replaySessions(first: $first)"`
	}

	variables := map[string]any{
		"first": replayFirst,
	}

	if err := c.Query(context.Background(), &query, variables); err != nil {
		return err
	}

	if isJSON() {
		return output.JSON(query.ReplaySessions.Nodes)
	}

	t := output.NewTable()
	t.Header("ID", "NAME", "COLLECTION", "ACTIVE ENTRY")
	for _, s := range query.ReplaySessions.Nodes {
		activeEntry := "-"
		if s.ActiveEntry != nil {
			activeEntry = s.ActiveEntry.ID
		}
		t.Row(s.ID, s.Name, s.Collection.Name, activeEntry)
	}
	t.Flush()

	fmt.Fprintf(rootCmd.OutOrStdout(), "\nTotal: %d\n", query.ReplaySessions.Count.Value)
	return nil
}

func runReplayGet(_ *cobra.Command, args []string) error {
	c, err := newClient()
	if err != nil {
		return err
	}

	type ReplayEntry struct {
		ID        string  `json:"id"`
		CreatedAt int64   `json:"created_at"`
		Error     *string `json:"error"`
		Raw       string  `json:"raw"`
		Request   *struct {
			ID     string `json:"id"`
			Method string `json:"method"`
			Host   string `json:"host"`
			Path   string `json:"path"`
		} `json:"request"`
	}

	type ReplaySession struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		Collection struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"collection"`
		ActiveEntry *struct {
			ID string `json:"id"`
		} `json:"active_entry" graphql:"activeEntry"`
		Entries struct {
			Nodes []ReplayEntry
		} `json:"entries" graphql:"entries(first: 50)"`
	}

	var query struct {
		ReplaySession *ReplaySession `graphql:"replaySession(id: $id)"`
	}

	variables := map[string]any{
		"id": graphql.ID(args[0]),
	}

	if err := c.Query(context.Background(), &query, variables); err != nil {
		return err
	}

	if query.ReplaySession == nil {
		return fmt.Errorf("replay session %s not found", args[0])
	}

	if isJSON() {
		return output.JSON(query.ReplaySession)
	}

	s := query.ReplaySession
	fmt.Printf("ID:         %s\n", s.ID)
	fmt.Printf("Name:       %s\n", s.Name)
	fmt.Printf("Collection: %s (%s)\n", s.Collection.Name, s.Collection.ID)
	if s.ActiveEntry != nil {
		fmt.Printf("Active Entry: %s\n", s.ActiveEntry.ID)
	}

	fmt.Printf("\n--- Entries (%d) ---\n", len(s.Entries.Nodes))
	t := output.NewTable()
	t.Header("ID", "REQUEST", "ERROR")
	for _, e := range s.Entries.Nodes {
		reqInfo := "-"
		if e.Request != nil {
			reqInfo = fmt.Sprintf("%s %s%s", e.Request.Method, e.Request.Host, e.Request.Path)
		}
		errStr := "-"
		if e.Error != nil {
			errStr = *e.Error
		}
		t.Row(e.ID, reqInfo, errStr)
	}
	t.Flush()

	return nil
}

func runReplayCreate(_ *cobra.Command, _ []string) error {
	c, err := newClient()
	if err != nil {
		return err
	}

	type RequestSourceInput struct {
		ID *string `json:"id,omitempty"`
	}

	type CreateReplaySessionInput struct {
		CollectionID *string             `json:"collectionId,omitempty"`
		RequestSource *RequestSourceInput `json:"requestSource,omitempty"`
	}

	input := CreateReplaySessionInput{}
	if replayCollectionID != "" {
		input.CollectionID = &replayCollectionID
	}
	if replaySourceID != "" {
		input.RequestSource = &RequestSourceInput{ID: &replaySourceID}
	}

	var mutation struct {
		CreateReplaySession struct {
			Session *struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"session"`
		} `graphql:"createReplaySession(input: $input)"`
	}

	variables := map[string]any{
		"input": input,
	}

	if err := c.Mutate(context.Background(), &mutation, variables); err != nil {
		return err
	}

	if mutation.CreateReplaySession.Session != nil {
		s := mutation.CreateReplaySession.Session
		fmt.Printf("Replay session created: %s (%s)\n", s.Name, s.ID)
	} else {
		return fmt.Errorf("failed to create replay session")
	}

	return nil
}

func runReplayDelete(_ *cobra.Command, args []string) error {
	c, err := newClient()
	if err != nil {
		return err
	}

	var mutation struct {
		DeleteReplaySessions struct {
			DeletedIDs []string `json:"deleted_ids" graphql:"deletedIds"`
		} `graphql:"deleteReplaySessions(ids: $ids)"`
	}

	ids := make([]graphql.ID, len(args))
	for i, a := range args {
		ids[i] = graphql.ID(a)
	}

	variables := map[string]any{
		"ids": ids,
	}

	if err := c.Mutate(context.Background(), &mutation, variables); err != nil {
		return err
	}

	fmt.Printf("Deleted %d replay session(s)\n", len(mutation.DeleteReplaySessions.DeletedIDs))
	return nil
}

func runReplayRename(_ *cobra.Command, args []string) error {
	c, err := newClient()
	if err != nil {
		return err
	}

	var mutation struct {
		RenameReplaySession struct {
			Session *struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"session"`
		} `graphql:"renameReplaySession(id: $id, name: $name)"`
	}

	variables := map[string]any{
		"id":   graphql.ID(args[0]),
		"name": args[1],
	}

	if err := c.Mutate(context.Background(), &mutation, variables); err != nil {
		return err
	}

	if mutation.RenameReplaySession.Session != nil {
		fmt.Printf("Renamed to: %s\n", mutation.RenameReplaySession.Session.Name)
	}
	return nil
}

func runReplayCollList(_ *cobra.Command, _ []string) error {
	c, err := newClient()
	if err != nil {
		return err
	}

	type Collection struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Sessions []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"sessions"`
	}

	var query struct {
		ReplaySessionCollections struct {
			Count struct {
				Value int
			}
			Nodes []Collection
		} `graphql:"replaySessionCollections(first: 100)"`
	}

	if err := c.Query(context.Background(), &query, nil); err != nil {
		return err
	}

	if isJSON() {
		return output.JSON(query.ReplaySessionCollections.Nodes)
	}

	t := output.NewTable()
	t.Header("ID", "NAME", "SESSIONS")
	for _, col := range query.ReplaySessionCollections.Nodes {
		t.Row(col.ID, col.Name, fmt.Sprintf("%d", len(col.Sessions)))
	}
	t.Flush()

	return nil
}

func runReplayCollCreate(_ *cobra.Command, _ []string) error {
	c, err := newClient()
	if err != nil {
		return err
	}

	type CreateReplaySessionCollectionInput struct {
		Name string `json:"name"`
	}

	var mutation struct {
		CreateReplaySessionCollection struct {
			Collection *struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"collection"`
		} `graphql:"createReplaySessionCollection(input: $input)"`
	}

	variables := map[string]any{
		"input": CreateReplaySessionCollectionInput{Name: replayCollName},
	}

	if err := c.Mutate(context.Background(), &mutation, variables); err != nil {
		return err
	}

	if mutation.CreateReplaySessionCollection.Collection != nil {
		col := mutation.CreateReplaySessionCollection.Collection
		fmt.Printf("Collection created: %s (%s)\n", col.Name, col.ID)
	}
	return nil
}

func runReplayCollDelete(_ *cobra.Command, args []string) error {
	c, err := newClient()
	if err != nil {
		return err
	}

	var mutation struct {
		DeleteReplaySessionCollection struct {
			DeletedID *string `json:"deleted_id" graphql:"deletedId"`
		} `graphql:"deleteReplaySessionCollection(id: $id)"`
	}

	variables := map[string]any{
		"id": graphql.ID(args[0]),
	}

	if err := c.Mutate(context.Background(), &mutation, variables); err != nil {
		return err
	}

	fmt.Println("Collection deleted.")
	return nil
}
