package cmd

import (
	"context"
	"fmt"

	graphql "github.com/hasura/go-graphql-client"
	"github.com/spf13/cobra"
	"github.com/vitorfhc/cgql/internal/output"
)

var automateCmd = &cobra.Command{
	Use:   "automate",
	Short: "Manage automate sessions for smart fuzzing",
}

var (
	automateFirst    int
	automateSourceID string
)

var automateListCmd = &cobra.Command{
	Use:   "list",
	Short: "List automate sessions",
	RunE:  runAutomateList,
}

var automateGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get an automate session by ID",
	Args:  cobra.ExactArgs(1),
	RunE:  runAutomateGet,
}

var automateCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new automate session",
	Long: `Create an automate session, optionally from an existing request.

Examples:
  cgql automate create
  cgql automate create --source-id 1`,
	RunE: runAutomateCreate,
}

var automateDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete an automate session",
	Args:  cobra.ExactArgs(1),
	RunE:  runAutomateDelete,
}

var automateRenameCmd = &cobra.Command{
	Use:   "rename <id> <name>",
	Short: "Rename an automate session",
	Args:  cobra.ExactArgs(2),
	RunE:  runAutomateRename,
}

var automateStartCmd = &cobra.Command{
	Use:   "start <session-id>",
	Short: "Start an automate task",
	Args:  cobra.ExactArgs(1),
	RunE:  runAutomateStart,
}

var automateCancelCmd = &cobra.Command{
	Use:   "cancel <task-id>",
	Short: "Cancel a running automate task",
	Args:  cobra.ExactArgs(1),
	RunE:  runAutomateCancel,
}

var automatePauseCmd = &cobra.Command{
	Use:   "pause <task-id>",
	Short: "Pause a running automate task",
	Args:  cobra.ExactArgs(1),
	RunE:  runAutomatePause,
}

var automateResumeCmd = &cobra.Command{
	Use:   "resume <task-id>",
	Short: "Resume a paused automate task",
	Args:  cobra.ExactArgs(1),
	RunE:  runAutomateResume,
}

var automateTasksCmd = &cobra.Command{
	Use:   "tasks",
	Short: "List running automate tasks",
	RunE:  runAutomateTasks,
}

var automateEntriesCmd = &cobra.Command{
	Use:   "entries <session-id>",
	Short: "List entries for an automate session",
	Args:  cobra.ExactArgs(1),
	RunE:  runAutomateEntries,
}

func init() {
	automateListCmd.Flags().IntVar(&automateFirst, "first", 20, "Number of sessions to return")
	automateCreateCmd.Flags().StringVar(&automateSourceID, "source-id", "", "Source request ID")

	automateCmd.AddCommand(automateListCmd)
	automateCmd.AddCommand(automateGetCmd)
	automateCmd.AddCommand(automateCreateCmd)
	automateCmd.AddCommand(automateDeleteCmd)
	automateCmd.AddCommand(automateRenameCmd)
	automateCmd.AddCommand(automateStartCmd)
	automateCmd.AddCommand(automateCancelCmd)
	automateCmd.AddCommand(automatePauseCmd)
	automateCmd.AddCommand(automateResumeCmd)
	automateCmd.AddCommand(automateTasksCmd)
	automateCmd.AddCommand(automateEntriesCmd)
	rootCmd.AddCommand(automateCmd)
}

func runAutomateList(_ *cobra.Command, _ []string) error {
	c, err := newClient()
	if err != nil {
		return err
	}

	type AutomateSession struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		CreatedAt int64  `json:"created_at"`
		Connection struct {
			Host  string `json:"host"`
			Port  int    `json:"port"`
			IsTLS bool   `json:"is_tls" graphql:"isTLS"`
		} `json:"connection"`
		Entries []struct {
			ID string `json:"id"`
		} `json:"entries"`
	}

	var query struct {
		AutomateSessions struct {
			Count struct {
				Value int
			}
			Nodes []AutomateSession
		} `graphql:"automateSessions(first: $first)"`
	}

	variables := map[string]any{
		"first": automateFirst,
	}

	if err := c.Query(context.Background(), &query, variables); err != nil {
		return err
	}

	if isJSON() {
		return output.JSON(query.AutomateSessions.Nodes)
	}

	t := output.NewTable()
	t.Header("ID", "NAME", "HOST", "PORT", "TLS", "ENTRIES")
	for _, s := range query.AutomateSessions.Nodes {
		t.Row(
			s.ID,
			s.Name,
			s.Connection.Host,
			fmt.Sprintf("%d", s.Connection.Port),
			fmt.Sprintf("%v", s.Connection.IsTLS),
			fmt.Sprintf("%d", len(s.Entries)),
		)
	}
	t.Flush()

	fmt.Fprintf(rootCmd.OutOrStdout(), "\nTotal: %d\n", query.AutomateSessions.Count.Value)
	return nil
}

func runAutomateGet(_ *cobra.Command, args []string) error {
	c, err := newClient()
	if err != nil {
		return err
	}

	type AutomateSession struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		CreatedAt int64  `json:"created_at"`
		Raw       string `json:"raw"`
		Connection struct {
			Host  string `json:"host"`
			Port  int    `json:"port"`
			IsTLS bool   `json:"is_tls" graphql:"isTLS"`
		} `json:"connection"`
		Settings struct {
			Strategy            string `json:"strategy"`
			CloseConnection     bool   `json:"close_connection" graphql:"closeConnection"`
			UpdateContentLength bool   `json:"update_content_length" graphql:"updateContentLength"`
			Concurrency         struct {
				Workers int `json:"workers"`
				Delay   int `json:"delay"`
			} `json:"concurrency"`
		} `json:"settings"`
		Entries []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"entries"`
	}

	var query struct {
		AutomateSession *AutomateSession `graphql:"automateSession(id: $id)"`
	}

	variables := map[string]any{
		"id": graphql.ID(args[0]),
	}

	if err := c.Query(context.Background(), &query, variables); err != nil {
		return err
	}

	if query.AutomateSession == nil {
		return fmt.Errorf("automate session %s not found", args[0])
	}

	if isJSON() {
		return output.JSON(query.AutomateSession)
	}

	s := query.AutomateSession
	fmt.Printf("ID:                   %s\n", s.ID)
	fmt.Printf("Name:                 %s\n", s.Name)
	fmt.Printf("Host:                 %s\n", s.Connection.Host)
	fmt.Printf("Port:                 %d\n", s.Connection.Port)
	fmt.Printf("TLS:                  %v\n", s.Connection.IsTLS)
	fmt.Printf("Strategy:             %s\n", s.Settings.Strategy)
	fmt.Printf("Workers:              %d\n", s.Settings.Concurrency.Workers)
	fmt.Printf("Delay:                %dms\n", s.Settings.Concurrency.Delay)
	fmt.Printf("Close Connection:     %v\n", s.Settings.CloseConnection)
	fmt.Printf("Update Content-Length: %v\n", s.Settings.UpdateContentLength)
	fmt.Printf("Created:              %d\n", s.CreatedAt)

	if len(s.Entries) > 0 {
		fmt.Printf("\n--- Entries (%d) ---\n", len(s.Entries))
		t := output.NewTable()
		t.Header("ID", "NAME")
		for _, e := range s.Entries {
			t.Row(e.ID, e.Name)
		}
		t.Flush()
	}

	return nil
}

func runAutomateCreate(_ *cobra.Command, _ []string) error {
	c, err := newClient()
	if err != nil {
		return err
	}

	type RequestSourceInput struct {
		ID *string `json:"id,omitempty"`
	}

	type CreateAutomateSessionInput struct {
		RequestSource *RequestSourceInput `json:"requestSource,omitempty"`
	}

	input := CreateAutomateSessionInput{}
	if automateSourceID != "" {
		input.RequestSource = &RequestSourceInput{ID: &automateSourceID}
	}

	var mutation struct {
		CreateAutomateSession struct {
			Session *struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"session"`
		} `graphql:"createAutomateSession(input: $input)"`
	}

	variables := map[string]any{
		"input": input,
	}

	if err := c.Mutate(context.Background(), &mutation, variables); err != nil {
		return err
	}

	if mutation.CreateAutomateSession.Session != nil {
		s := mutation.CreateAutomateSession.Session
		fmt.Printf("Automate session created: %s (%s)\n", s.Name, s.ID)
	} else {
		return fmt.Errorf("failed to create automate session")
	}

	return nil
}

func runAutomateDelete(_ *cobra.Command, args []string) error {
	c, err := newClient()
	if err != nil {
		return err
	}

	var mutation struct {
		DeleteAutomateSession struct {
			DeletedID *string `json:"deleted_id" graphql:"deletedId"`
		} `graphql:"deleteAutomateSession(id: $id)"`
	}

	variables := map[string]any{
		"id": graphql.ID(args[0]),
	}

	if err := c.Mutate(context.Background(), &mutation, variables); err != nil {
		return err
	}

	fmt.Println("Automate session deleted.")
	return nil
}

func runAutomateRename(_ *cobra.Command, args []string) error {
	c, err := newClient()
	if err != nil {
		return err
	}

	var mutation struct {
		RenameAutomateSession struct {
			Session *struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"session"`
		} `graphql:"renameAutomateSession(id: $id, name: $name)"`
	}

	variables := map[string]any{
		"id":   graphql.ID(args[0]),
		"name": args[1],
	}

	if err := c.Mutate(context.Background(), &mutation, variables); err != nil {
		return err
	}

	if mutation.RenameAutomateSession.Session != nil {
		fmt.Printf("Renamed to: %s\n", mutation.RenameAutomateSession.Session.Name)
	}
	return nil
}

func runAutomateStart(_ *cobra.Command, args []string) error {
	c, err := newClient()
	if err != nil {
		return err
	}

	var mutation struct {
		StartAutomateTask struct {
			AutomateTask *struct {
				ID string `json:"id"`
			} `json:"automateTask" graphql:"automateTask"`
		} `graphql:"startAutomateTask(automateSessionId: $automateSessionId)"`
	}

	variables := map[string]any{
		"automateSessionId": graphql.ID(args[0]),
	}

	if err := c.Mutate(context.Background(), &mutation, variables); err != nil {
		return err
	}

	if mutation.StartAutomateTask.AutomateTask != nil {
		fmt.Printf("Automate task started: %s\n", mutation.StartAutomateTask.AutomateTask.ID)
	} else {
		return fmt.Errorf("failed to start automate task")
	}

	return nil
}

func runAutomateCancel(_ *cobra.Command, args []string) error {
	c, err := newClient()
	if err != nil {
		return err
	}

	var mutation struct {
		CancelAutomateTask struct {
			CancelledID *string `json:"cancelled_id" graphql:"cancelledId"`
		} `graphql:"cancelAutomateTask(id: $id)"`
	}

	variables := map[string]any{
		"id": graphql.ID(args[0]),
	}

	if err := c.Mutate(context.Background(), &mutation, variables); err != nil {
		return err
	}

	fmt.Println("Automate task cancelled.")
	return nil
}

func runAutomatePause(_ *cobra.Command, args []string) error {
	c, err := newClient()
	if err != nil {
		return err
	}

	var mutation struct {
		PauseAutomateTask struct {
			AutomateTask *struct {
				ID     string `json:"id"`
				Paused bool   `json:"paused"`
			} `json:"automateTask" graphql:"automateTask"`
		} `graphql:"pauseAutomateTask(id: $id)"`
	}

	variables := map[string]any{
		"id": graphql.ID(args[0]),
	}

	if err := c.Mutate(context.Background(), &mutation, variables); err != nil {
		return err
	}

	fmt.Println("Automate task paused.")
	return nil
}

func runAutomateResume(_ *cobra.Command, args []string) error {
	c, err := newClient()
	if err != nil {
		return err
	}

	var mutation struct {
		ResumeAutomateTask struct {
			AutomateTask *struct {
				ID     string `json:"id"`
				Paused bool   `json:"paused"`
			} `json:"automateTask" graphql:"automateTask"`
		} `graphql:"resumeAutomateTask(id: $id)"`
	}

	variables := map[string]any{
		"id": graphql.ID(args[0]),
	}

	if err := c.Mutate(context.Background(), &mutation, variables); err != nil {
		return err
	}

	fmt.Println("Automate task resumed.")
	return nil
}

func runAutomateTasks(_ *cobra.Command, _ []string) error {
	c, err := newClient()
	if err != nil {
		return err
	}

	type AutomateTask struct {
		ID     string `json:"id"`
		Paused bool   `json:"paused"`
		Entry  struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			Session struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"session"`
		} `json:"entry"`
	}

	var query struct {
		AutomateTasks struct {
			Count struct {
				Value int
			}
			Nodes []AutomateTask
		} `graphql:"automateTasks(first: 50)"`
	}

	if err := c.Query(context.Background(), &query, nil); err != nil {
		return err
	}

	if isJSON() {
		return output.JSON(query.AutomateTasks.Nodes)
	}

	t := output.NewTable()
	t.Header("TASK ID", "PAUSED", "ENTRY", "SESSION")
	for _, task := range query.AutomateTasks.Nodes {
		t.Row(
			task.ID,
			fmt.Sprintf("%v", task.Paused),
			fmt.Sprintf("%s (%s)", task.Entry.Name, task.Entry.ID),
			fmt.Sprintf("%s (%s)", task.Entry.Session.Name, task.Entry.Session.ID),
		)
	}
	t.Flush()

	return nil
}

func runAutomateEntries(_ *cobra.Command, args []string) error {
	c, err := newClient()
	if err != nil {
		return err
	}

	type AutomateEntry struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		CreatedAt int64  `json:"created_at"`
	}

	type AutomateSession struct {
		ID      string          `json:"id"`
		Name    string          `json:"name"`
		Entries []AutomateEntry `json:"entries"`
	}

	var query struct {
		AutomateSession *AutomateSession `graphql:"automateSession(id: $id)"`
	}

	variables := map[string]any{
		"id": graphql.ID(args[0]),
	}

	if err := c.Query(context.Background(), &query, variables); err != nil {
		return err
	}

	if query.AutomateSession == nil {
		return fmt.Errorf("automate session %s not found", args[0])
	}

	if isJSON() {
		return output.JSON(query.AutomateSession.Entries)
	}

	t := output.NewTable()
	t.Header("ID", "NAME", "CREATED")
	for _, e := range query.AutomateSession.Entries {
		t.Row(e.ID, e.Name, fmt.Sprintf("%d", e.CreatedAt))
	}
	t.Flush()

	return nil
}
