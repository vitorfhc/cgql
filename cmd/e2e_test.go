//go:build e2e

package cmd

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// e2eSetup skips if CAIDO_TOKEN is unset; writes a temp config with real URL+token.
func e2eSetup(t *testing.T) {
	t.Helper()

	token := os.Getenv("CAIDO_TOKEN")
	if token == "" {
		t.Skip("CAIDO_TOKEN not set, skipping e2e tests")
	}

	url := os.Getenv("CAIDO_URL")
	if url == "" {
		url = "http://localhost:8080"
	}

	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	configDir := filepath.Join(tmpDir, ".cgql")
	_ = os.MkdirAll(configDir, 0700)

	cfg := map[string]string{
		"url":          url,
		"access_token": token,
	}
	data, _ := json.Marshal(cfg)
	_ = os.WriteFile(filepath.Join(configDir, "config.json"), data, 0600)
}

// resetFlags resets all package-level flag variables to their defaults.
func resetFlags() {
	outputFormat = "table"
	configURL = ""
	configToken = ""
	reqFilter = ""
	reqFirst = 20
	reqOrderBy = "ID"
	reqOrder = "DESC"
	reqScopeID = ""
	findingReporter = ""
	findingFirst = 20
	findingOrderBy = "ID"
	findingOrder = "DESC"
	findingTitle = ""
	findingDescription = ""
	findingDedupeKey = ""
	findingRequestID = ""
	replayFirst = 20
	replayCollectionID = ""
	replaySourceID = ""
	replayCollName = ""
	automateFirst = 20
	automateSourceID = ""
}

// captureOutput captures everything written to os.Stdout during fn().
func captureOutput(fn func()) string {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	outCh := make(chan string)
	go func() {
		var buf bytes.Buffer
		io.Copy(&buf, r)
		outCh <- buf.String()
	}()

	fn()

	w.Close()
	os.Stdout = old
	result := <-outCh
	r.Close()
	return result
}

// runCmd resets flags, captures stdout+cobra buffer, calls executeCommand, fatals on error.
func runCmd(t *testing.T, args ...string) string {
	t.Helper()
	resetFlags()

	var cobraOut string
	var cmdErr error

	stdoutOutput := captureOutput(func() {
		cobraOut, cmdErr = executeCommand(args...)
	})

	if cmdErr != nil {
		t.Fatalf("command %v failed: %v\nstdout: %s\ncobra: %s", args, cmdErr, stdoutOutput, cobraOut)
	}

	return stdoutOutput + cobraOut
}

// runCmdExpectErr is like runCmd but returns the error instead of fataling.
func runCmdExpectErr(t *testing.T, args ...string) (string, error) {
	t.Helper()
	resetFlags()

	var cobraOut string
	var cmdErr error

	stdoutOutput := captureOutput(func() {
		cobraOut, cmdErr = executeCommand(args...)
	})

	return stdoutOutput + cobraOut, cmdErr
}

// runCmdJSON runs the command with -o json appended and validates JSON output.
func runCmdJSON(t *testing.T, args ...string) string {
	t.Helper()
	args = append(args, "-o", "json")
	out := runCmd(t, args...)
	trimmed := strings.TrimSpace(out)
	if !json.Valid([]byte(trimmed)) {
		t.Fatalf("output is not valid JSON for %v:\n%s", args, out)
	}
	return out
}

// extractID extracts an ID from output given a prefix.
// Handles both "prefix: ID" and "prefix: Name (ID)" patterns.
func extractID(output, prefix string) string {
	for _, line := range strings.Split(output, "\n") {
		if idx := strings.Index(line, prefix); idx >= 0 {
			rest := strings.TrimSpace(line[idx+len(prefix):])
			if lparen := strings.LastIndex(rest, "("); lparen >= 0 {
				if rparen := strings.LastIndex(rest, ")"); rparen > lparen {
					return rest[lparen+1 : rparen]
				}
			}
			return rest
		}
	}
	return ""
}

func TestE2EConfigure(t *testing.T) {
	t.Run("url and token flags", func(t *testing.T) {
		tmpDir := t.TempDir()
		t.Setenv("HOME", tmpDir)

		runCmd(t, "configure", "--url", "http://test.local:8080", "--token", "test-tok")

		data, err := os.ReadFile(filepath.Join(tmpDir, ".cgql", "config.json"))
		if err != nil {
			t.Fatalf("reading config: %v", err)
		}

		var cfg map[string]string
		json.Unmarshal(data, &cfg)

		if cfg["url"] != "http://test.local:8080" {
			t.Errorf("url = %q, want %q", cfg["url"], "http://test.local:8080")
		}
		if cfg["access_token"] != "test-tok" {
			t.Errorf("token = %q, want %q", cfg["access_token"], "test-tok")
		}
	})

	t.Run("url and CGQL_TOKEN env", func(t *testing.T) {
		tmpDir := t.TempDir()
		t.Setenv("HOME", tmpDir)
		t.Setenv("CGQL_TOKEN", "env-tok")

		runCmd(t, "configure", "--url", "http://env.local:8080")

		data, err := os.ReadFile(filepath.Join(tmpDir, ".cgql", "config.json"))
		if err != nil {
			t.Fatalf("reading config: %v", err)
		}

		var cfg map[string]string
		json.Unmarshal(data, &cfg)

		if cfg["access_token"] != "env-tok" {
			t.Errorf("token = %q, want %q", cfg["access_token"], "env-tok")
		}
	})

	t.Run("trailing slash stripped", func(t *testing.T) {
		tmpDir := t.TempDir()
		t.Setenv("HOME", tmpDir)

		runCmd(t, "configure", "--url", "http://test.local:8080/", "--token", "tok")

		data, _ := os.ReadFile(filepath.Join(tmpDir, ".cgql", "config.json"))
		var cfg map[string]string
		json.Unmarshal(data, &cfg)

		if cfg["url"] != "http://test.local:8080" {
			t.Errorf("url = %q, want trailing slash stripped", cfg["url"])
		}
	})
}

func TestE2EAuth(t *testing.T) {
	e2eSetup(t)

	t.Run("auth test", func(t *testing.T) {
		out := runCmd(t, "auth", "test")
		if !strings.Contains(out, "Authentication successful") {
			t.Errorf("expected 'Authentication successful' in output, got: %s", out)
		}
	})

	t.Run("auth test json flag", func(t *testing.T) {
		_, err := runCmdExpectErr(t, "auth", "test", "-o", "json")
		if err != nil {
			t.Errorf("auth test with -o json should not error: %v", err)
		}
	})
}

func TestE2ERequests(t *testing.T) {
	e2eSetup(t)

	var firstRequestID string

	t.Run("list table", func(t *testing.T) {
		out := runCmd(t, "requests", "list")
		if !strings.Contains(out, "Total:") {
			t.Errorf("expected 'Total:' in output, got: %s", out)
		}
	})

	t.Run("list json", func(t *testing.T) {
		out := runCmdJSON(t, "requests", "list")
		var requests []map[string]any
		if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &requests); err != nil {
			t.Fatalf("failed to parse JSON: %v", err)
		}
		if len(requests) > 0 {
			if id, ok := requests[0]["id"].(string); ok {
				firstRequestID = id
			}
		}
	})

	t.Run("list first 5", func(t *testing.T) {
		runCmd(t, "requests", "list", "--first", "5")
	})

	t.Run("list order-by", func(t *testing.T) {
		runCmd(t, "requests", "list", "--order-by", "HOST", "--order", "ASC")
	})

	t.Run("list filter", func(t *testing.T) {
		runCmd(t, "requests", "list", "--filter", `req.method.eq:"GET"`)
	})

	t.Run("list scope-id nonexistent", func(t *testing.T) {
		_, err := runCmdExpectErr(t, "requests", "list", "--scope-id", "nonexistent")
		if err == nil {
			t.Error("expected error for nonexistent scope ID")
		}
	})

	t.Run("alias req list", func(t *testing.T) {
		runCmd(t, "req", "list")
	})

	t.Run("get table", func(t *testing.T) {
		if firstRequestID == "" {
			t.Skip("no requests available")
		}
		out := runCmd(t, "requests", "get", firstRequestID)
		if !strings.Contains(out, "Method:") {
			t.Errorf("expected 'Method:' in output, got: %s", out)
		}
	})

	t.Run("get json", func(t *testing.T) {
		if firstRequestID == "" {
			t.Skip("no requests available")
		}
		out := runCmdJSON(t, "requests", "get", firstRequestID)
		if !strings.Contains(out, `"id"`) {
			t.Errorf("expected '\"id\"' in JSON output, got: %s", out)
		}
	})

	t.Run("delete nonexistent", func(t *testing.T) {
		out := runCmd(t, "requests", "delete", "--filter", `req.host.eq:"e2e-nonexistent-12345.invalid"`)
		if !strings.Contains(out, "Delete task started") {
			t.Errorf("expected 'Delete task started' in output, got: %s", out)
		}
	})
}

func TestE2EResponses(t *testing.T) {
	e2eSetup(t)

	// Get a request ID
	reqListOut := runCmdJSON(t, "requests", "list", "--first", "1")
	var requests []map[string]any
	json.Unmarshal([]byte(strings.TrimSpace(reqListOut)), &requests)
	if len(requests) == 0 {
		t.Skip("no requests available")
	}

	requestID := requests[0]["id"].(string)
	reqGetOut := runCmdJSON(t, "requests", "get", requestID)

	var reqDetail map[string]any
	json.Unmarshal([]byte(strings.TrimSpace(reqGetOut)), &reqDetail)

	resp, ok := reqDetail["response"].(map[string]any)
	if !ok || resp == nil {
		t.Skip("first request has no response")
	}
	responseID := resp["id"].(string)

	t.Run("get table", func(t *testing.T) {
		out := runCmd(t, "responses", "get", responseID)
		if !strings.Contains(out, "Status:") {
			t.Errorf("expected 'Status:' in output, got: %s", out)
		}
	})

	t.Run("get json", func(t *testing.T) {
		out := runCmdJSON(t, "responses", "get", responseID)
		if !strings.Contains(out, `"status_code"`) {
			t.Errorf("expected '\"status_code\"' in JSON output, got: %s", out)
		}
	})

	t.Run("alias resp get", func(t *testing.T) {
		runCmd(t, "resp", "get", responseID)
	})
}

func TestE2EFindings(t *testing.T) {
	e2eSetup(t)

	// Get a request ID
	reqOut := runCmdJSON(t, "requests", "list", "--first", "1")
	var requests []map[string]any
	json.Unmarshal([]byte(strings.TrimSpace(reqOut)), &requests)
	if len(requests) == 0 {
		t.Fatal("no requests available for findings test")
	}
	requestID := requests[0]["id"].(string)

	var findingID, findingID2 string

	t.Run("create basic", func(t *testing.T) {
		out := runCmd(t, "findings", "create",
			"--request-id", requestID,
			"--title", "E2E Basic",
			"--reporter", "cgql-e2e-test")
		findingID = extractID(out, "Finding created: ")
		if findingID == "" {
			t.Fatal("failed to extract finding ID from:", out)
		}
	})

	t.Run("create full", func(t *testing.T) {
		out := runCmd(t, "findings", "create",
			"--request-id", requestID,
			"--title", "E2E Full",
			"--reporter", "cgql-e2e-test",
			"--description", "desc",
			"--dedupe-key", "e2e-dk")
		findingID2 = extractID(out, "Finding created: ")
		if findingID2 == "" {
			t.Fatal("failed to extract finding ID from:", out)
		}
	})

	t.Run("list table", func(t *testing.T) {
		out := runCmd(t, "findings", "list")
		if !strings.Contains(out, "Total:") {
			t.Errorf("expected 'Total:' in output, got: %s", out)
		}
	})

	t.Run("list json", func(t *testing.T) {
		runCmdJSON(t, "findings", "list")
	})

	t.Run("list by reporter", func(t *testing.T) {
		out := runCmdJSON(t, "findings", "list", "--reporter", "cgql-e2e-test")
		if !strings.Contains(out, "E2E") {
			t.Errorf("expected findings with 'E2E' in output, got: %s", out)
		}
	})

	t.Run("list ordered", func(t *testing.T) {
		runCmd(t, "findings", "list", "--first", "5", "--order-by", "CREATED_AT", "--order", "ASC")
	})

	t.Run("get table", func(t *testing.T) {
		if findingID == "" {
			t.Skip("no finding ID")
		}
		out := runCmd(t, "findings", "get", findingID)
		if !strings.Contains(out, "E2E Basic") {
			t.Errorf("expected title in output, got: %s", out)
		}
	})

	t.Run("get json", func(t *testing.T) {
		if findingID == "" {
			t.Skip("no finding ID")
		}
		out := runCmdJSON(t, "findings", "get", findingID)
		if !strings.Contains(out, "E2E Basic") {
			t.Errorf("expected title in JSON output, got: %s", out)
		}
	})

	t.Run("update title", func(t *testing.T) {
		if findingID == "" {
			t.Skip("no finding ID")
		}
		out := runCmd(t, "findings", "update", findingID, "--title", "E2E Updated")
		if !strings.Contains(out, "Finding updated:") {
			t.Errorf("expected 'Finding updated:' in output, got: %s", out)
		}
	})

	t.Run("update description", func(t *testing.T) {
		if findingID == "" {
			t.Skip("no finding ID")
		}
		out := runCmd(t, "findings", "update", findingID, "--description", "new desc")
		if !strings.Contains(out, "Finding updated:") {
			t.Errorf("expected 'Finding updated:' in output, got: %s", out)
		}
	})

	t.Run("delete by ID", func(t *testing.T) {
		if findingID == "" {
			t.Skip("no finding ID")
		}
		out := runCmd(t, "findings", "delete", findingID)
		if !strings.Contains(out, "Deleted") {
			t.Errorf("expected 'Deleted' in output, got: %s", out)
		}
	})

	t.Run("delete by reporter", func(t *testing.T) {
		out := runCmd(t, "findings", "delete", "--reporter", "cgql-e2e-test")
		if !strings.Contains(out, "Deleted") {
			t.Errorf("expected 'Deleted' in output, got: %s", out)
		}
	})
}

func TestE2EReplay(t *testing.T) {
	e2eSetup(t)

	// Get a request ID if available
	reqOut := runCmdJSON(t, "requests", "list", "--first", "1")
	var requests []map[string]any
	json.Unmarshal([]byte(strings.TrimSpace(reqOut)), &requests)
	var requestID string
	if len(requests) > 0 {
		requestID = requests[0]["id"].(string)
	}

	var collectionID string
	var sessionID, sessionID2, sessionID3 string

	t.Run("collections create", func(t *testing.T) {
		out := runCmd(t, "replay", "collections", "create", "--name", "E2E Collection")
		collectionID = extractID(out, "Collection created: ")
		if collectionID == "" {
			t.Fatal("failed to extract collection ID from:", out)
		}
	})

	t.Run("collections list table", func(t *testing.T) {
		out := runCmd(t, "replay", "collections", "list")
		if !strings.Contains(out, "E2E Collection") {
			t.Errorf("expected 'E2E Collection' in output, got: %s", out)
		}
	})

	t.Run("collections list json", func(t *testing.T) {
		runCmdJSON(t, "replay", "collections", "list")
	})

	t.Run("create", func(t *testing.T) {
		out := runCmd(t, "replay", "create")
		sessionID = extractID(out, "Replay session created: ")
		if sessionID == "" {
			t.Fatal("failed to extract session ID from:", out)
		}
	})

	t.Run("create with collection", func(t *testing.T) {
		if collectionID == "" {
			t.Skip("no collection ID")
		}
		out := runCmd(t, "replay", "create", "--collection-id", collectionID)
		sessionID2 = extractID(out, "Replay session created: ")
		if sessionID2 == "" {
			t.Fatal("failed to extract session ID from:", out)
		}
	})

	t.Run("create with source", func(t *testing.T) {
		if requestID == "" {
			t.Skip("no requests available")
		}
		out := runCmd(t, "replay", "create", "--source-id", requestID)
		sessionID3 = extractID(out, "Replay session created: ")
		if sessionID3 == "" {
			t.Fatal("failed to extract session ID from:", out)
		}
	})

	t.Run("list table", func(t *testing.T) {
		out := runCmd(t, "replay", "list")
		if !strings.Contains(out, "Total:") {
			t.Errorf("expected 'Total:' in output, got: %s", out)
		}
	})

	t.Run("list json", func(t *testing.T) {
		runCmdJSON(t, "replay", "list")
	})

	t.Run("list first 5", func(t *testing.T) {
		runCmd(t, "replay", "list", "--first", "5")
	})

	t.Run("get table", func(t *testing.T) {
		if sessionID == "" {
			t.Skip("no session ID")
		}
		out := runCmd(t, "replay", "get", sessionID)
		if !strings.Contains(out, "ID:") {
			t.Errorf("expected 'ID:' in output, got: %s", out)
		}
	})

	t.Run("get json", func(t *testing.T) {
		if sessionID == "" {
			t.Skip("no session ID")
		}
		runCmdJSON(t, "replay", "get", sessionID)
	})

	t.Run("rename", func(t *testing.T) {
		if sessionID == "" {
			t.Skip("no session ID")
		}
		out := runCmd(t, "replay", "rename", sessionID, "E2E Renamed")
		if !strings.Contains(out, "Renamed to:") {
			t.Errorf("expected 'Renamed to:' in output, got: %s", out)
		}
	})

	t.Run("cleanup sessions", func(t *testing.T) {
		var ids []string
		if sessionID != "" {
			ids = append(ids, sessionID)
		}
		if sessionID2 != "" {
			ids = append(ids, sessionID2)
		}
		if sessionID3 != "" {
			ids = append(ids, sessionID3)
		}
		if len(ids) == 0 {
			t.Skip("no sessions to clean up")
		}
		args := append([]string{"replay", "delete"}, ids...)
		out := runCmd(t, args...)
		if !strings.Contains(out, "Deleted") {
			t.Errorf("expected 'Deleted' in output, got: %s", out)
		}
	})

	t.Run("cleanup collection", func(t *testing.T) {
		if collectionID == "" {
			t.Skip("no collection to clean up")
		}
		out := runCmd(t, "replay", "collections", "delete", collectionID)
		if !strings.Contains(out, "Collection deleted") {
			t.Errorf("expected 'Collection deleted' in output, got: %s", out)
		}
	})
}

func TestE2EAutomate(t *testing.T) {
	e2eSetup(t)

	// Get a request ID if available
	reqOut := runCmdJSON(t, "requests", "list", "--first", "1")
	var requests []map[string]any
	json.Unmarshal([]byte(strings.TrimSpace(reqOut)), &requests)
	var requestID string
	if len(requests) > 0 {
		requestID = requests[0]["id"].(string)
	}

	var sessionID, sessionID2 string

	t.Run("create", func(t *testing.T) {
		out := runCmd(t, "automate", "create")
		sessionID = extractID(out, "Automate session created: ")
		if sessionID == "" {
			t.Fatal("failed to extract session ID from:", out)
		}
	})

	t.Run("create with source", func(t *testing.T) {
		if requestID == "" {
			t.Skip("no requests available")
		}
		out := runCmd(t, "automate", "create", "--source-id", requestID)
		sessionID2 = extractID(out, "Automate session created: ")
		if sessionID2 == "" {
			t.Fatal("failed to extract session ID from:", out)
		}
	})

	t.Run("list table", func(t *testing.T) {
		out := runCmd(t, "automate", "list")
		if !strings.Contains(out, "Total:") {
			t.Errorf("expected 'Total:' in output, got: %s", out)
		}
	})

	t.Run("list json", func(t *testing.T) {
		runCmdJSON(t, "automate", "list")
	})

	t.Run("list first 5", func(t *testing.T) {
		runCmd(t, "automate", "list", "--first", "5")
	})

	t.Run("get table", func(t *testing.T) {
		if sessionID == "" {
			t.Skip("no session ID")
		}
		out := runCmd(t, "automate", "get", sessionID)
		if !strings.Contains(out, "ID:") {
			t.Errorf("expected 'ID:' in output, got: %s", out)
		}
	})

	t.Run("get json", func(t *testing.T) {
		if sessionID == "" {
			t.Skip("no session ID")
		}
		runCmdJSON(t, "automate", "get", sessionID)
	})

	t.Run("rename", func(t *testing.T) {
		if sessionID == "" {
			t.Skip("no session ID")
		}
		out := runCmd(t, "automate", "rename", sessionID, "E2E Renamed")
		if !strings.Contains(out, "Renamed to:") {
			t.Errorf("expected 'Renamed to:' in output, got: %s", out)
		}
	})

	t.Run("entries table", func(t *testing.T) {
		if sessionID == "" {
			t.Skip("no session ID")
		}
		runCmd(t, "automate", "entries", sessionID)
	})

	t.Run("entries json", func(t *testing.T) {
		if sessionID == "" {
			t.Skip("no session ID")
		}
		runCmdJSON(t, "automate", "entries", sessionID)
	})

	t.Run("tasks table", func(t *testing.T) {
		runCmd(t, "automate", "tasks")
	})

	t.Run("tasks json", func(t *testing.T) {
		runCmdJSON(t, "automate", "tasks")
	})

	var taskID string
	t.Run("start", func(t *testing.T) {
		if sessionID == "" {
			t.Skip("no session ID")
		}
		out, err := runCmdExpectErr(t, "automate", "start", sessionID)
		if err != nil {
			t.Logf("automate start failed (expected if no payloads): %v", err)
			return
		}
		taskID = extractID(out, "Automate task started: ")
	})

	t.Run("pause", func(t *testing.T) {
		if taskID == "" {
			t.Skip("no task ID")
		}
		out := runCmd(t, "automate", "pause", taskID)
		if !strings.Contains(out, "paused") {
			t.Errorf("expected 'paused' in output, got: %s", out)
		}
	})

	t.Run("resume", func(t *testing.T) {
		if taskID == "" {
			t.Skip("no task ID")
		}
		out := runCmd(t, "automate", "resume", taskID)
		if !strings.Contains(out, "resumed") {
			t.Errorf("expected 'resumed' in output, got: %s", out)
		}
	})

	t.Run("cancel", func(t *testing.T) {
		if taskID == "" {
			t.Skip("no task ID")
		}
		out := runCmd(t, "automate", "cancel", taskID)
		if !strings.Contains(out, "cancelled") {
			t.Errorf("expected 'cancelled' in output, got: %s", out)
		}
	})

	t.Run("cleanup", func(t *testing.T) {
		if sessionID != "" {
			out := runCmd(t, "automate", "delete", sessionID)
			if !strings.Contains(out, "deleted") {
				t.Errorf("expected 'deleted' in output, got: %s", out)
			}
		}
		if sessionID2 != "" {
			out := runCmd(t, "automate", "delete", sessionID2)
			if !strings.Contains(out, "deleted") {
				t.Errorf("expected 'deleted' in output, got: %s", out)
			}
		}
	})
}

func TestE2EGlobalOutputFlag(t *testing.T) {
	e2eSetup(t)

	t.Run("short flag json", func(t *testing.T) {
		out := runCmd(t, "requests", "list", "-o", "json")
		if !json.Valid([]byte(strings.TrimSpace(out))) {
			t.Errorf("expected valid JSON with -o json, got: %s", out)
		}
	})

	t.Run("long flag json", func(t *testing.T) {
		out := runCmd(t, "requests", "list", "--output", "json")
		if !json.Valid([]byte(strings.TrimSpace(out))) {
			t.Errorf("expected valid JSON with --output json, got: %s", out)
		}
	})

	t.Run("default table", func(t *testing.T) {
		out := runCmd(t, "requests", "list")
		trimmed := strings.TrimSpace(out)
		if json.Valid([]byte(trimmed)) && strings.HasPrefix(trimmed, "[") {
			t.Errorf("default output should be table, not JSON")
		}
	})
}
