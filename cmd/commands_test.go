package cmd

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// setupTestConfig creates a temporary config for tests
func setupTestConfig(t *testing.T, serverURL string) {
	t.Helper()
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	configDir := filepath.Join(tmpDir, ".cgql")
	_ = os.MkdirAll(configDir, 0700)

	cfg := map[string]string{
		"url":          serverURL,
		"access_token": "test-token",
	}
	data, _ := json.Marshal(cfg)
	_ = os.WriteFile(filepath.Join(configDir, "config.json"), data, 0600)
}

func mockGraphQLServer(t *testing.T, responses map[string]any) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Query     string         `json:"query"`
			Variables map[string]any `json:"variables"`
		}
		json.NewDecoder(r.Body).Decode(&body)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"data": responses,
		})
	}))
}

func executeCommand(args ...string) (string, error) {
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs(args)

	err := rootCmd.Execute()
	return buf.String(), err
}

func TestAuthTestCommand(t *testing.T) {
	server := mockGraphQLServer(t, map[string]any{
		"viewer": map[string]any{
			"id": "user-123",
		},
	})
	defer server.Close()

	setupTestConfig(t, server.URL)

	// Reset output format
	outputFormat = "table"

	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	_, err := executeCommand("auth", "test")

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	buf.ReadFrom(r)

	if err != nil {
		t.Fatalf("auth test error: %v", err)
	}
}

func TestRequestsListCommand(t *testing.T) {
	server := mockGraphQLServer(t, map[string]any{
		"requests": map[string]any{
			"count": map[string]any{"value": 1},
			"nodes": []map[string]any{
				{
					"id":     "1",
					"host":   "example.com",
					"method": "GET",
					"path":   "/api/test",
					"query":  "",
					"isTls":  true,
					"length": 100,
					"source": "INTERCEPT",
					"response": map[string]any{
						"statusCode":    200,
						"length":        500,
						"roundtripTime": 50,
					},
				},
			},
		},
	})
	defer server.Close()

	setupTestConfig(t, server.URL)
	outputFormat = "table"

	_, err := executeCommand("requests", "list")
	if err != nil {
		t.Fatalf("requests list error: %v", err)
	}
}

func TestFindingsListCommand(t *testing.T) {
	server := mockGraphQLServer(t, map[string]any{
		"findings": map[string]any{
			"count": map[string]any{"value": 1},
			"nodes": []map[string]any{
				{
					"id":       "1",
					"title":    "XSS Vulnerability",
					"host":     "example.com",
					"path":     "/search",
					"reporter": "manual",
				},
			},
		},
	})
	defer server.Close()

	setupTestConfig(t, server.URL)
	outputFormat = "table"

	_, err := executeCommand("findings", "list")
	if err != nil {
		t.Fatalf("findings list error: %v", err)
	}
}

func TestReplayListCommand(t *testing.T) {
	server := mockGraphQLServer(t, map[string]any{
		"replaySessions": map[string]any{
			"count": map[string]any{"value": 1},
			"nodes": []map[string]any{
				{
					"id":   "1",
					"name": "Test Session",
					"collection": map[string]any{
						"id":   "col-1",
						"name": "Default",
					},
				},
			},
		},
	})
	defer server.Close()

	setupTestConfig(t, server.URL)
	outputFormat = "table"

	_, err := executeCommand("replay", "list")
	if err != nil {
		t.Fatalf("replay list error: %v", err)
	}
}

func TestAutomateListCommand(t *testing.T) {
	server := mockGraphQLServer(t, map[string]any{
		"automateSessions": map[string]any{
			"count": map[string]any{"value": 1},
			"nodes": []map[string]any{
				{
					"id":        "1",
					"name":      "Test Automate",
					"createdAt": "1234567890",
					"connection": map[string]any{
						"host":  "example.com",
						"port":  443,
						"isTLS": true,
					},
					"entries": []map[string]any{},
				},
			},
		},
	})
	defer server.Close()

	setupTestConfig(t, server.URL)
	outputFormat = "table"

	_, err := executeCommand("automate", "list")
	if err != nil {
		t.Fatalf("automate list error: %v", err)
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		input    string
		max      int
		expected string
	}{
		{"short", 10, "short"},
		{"a very long string here", 10, "a very ..."},
		{"exactly10!", 10, "exactly10!"},
	}

	for _, tt := range tests {
		result := truncate(tt.input, tt.max)
		if result != tt.expected {
			t.Errorf("truncate(%q, %d) = %q, want %q", tt.input, tt.max, result, tt.expected)
		}
	}
}

func TestHelpers(t *testing.T) {
	outputFormat = "json"
	if !isJSON() {
		t.Error("isJSON() should return true when format is json")
	}

	outputFormat = "table"
	if isJSON() {
		t.Error("isJSON() should return false when format is table")
	}
}
