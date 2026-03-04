package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/vitorfhc/cgql/internal/config"
)

func newMockServer(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	return httptest.NewServer(handler)
}

func TestNewClient(t *testing.T) {
	cfg := &config.Config{
		URL:         "http://localhost:8080",
		AccessToken: "test-token",
	}

	c := New(cfg)
	if c == nil {
		t.Fatal("New() returned nil")
	}
	if c.gql == nil {
		t.Fatal("GraphQL client is nil")
	}
}

func TestAuthTransport(t *testing.T) {
	var receivedAuth string

	server := newMockServer(t, func(w http.ResponseWriter, r *http.Request) {
		receivedAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"viewer": map[string]any{
					"id": "test-id",
				},
			},
		})
	})
	defer server.Close()

	cfg := &config.Config{
		URL:         server.URL,
		AccessToken: "my-secret-token",
	}

	c := New(cfg)

	var query struct {
		Viewer struct {
			ID string `graphql:"id"`
		} `graphql:"viewer"`
	}

	err := c.Query(context.Background(), &query, nil)
	if err != nil {
		t.Fatalf("Query() error: %v", err)
	}

	if receivedAuth != "Bearer my-secret-token" {
		t.Errorf("Authorization header = %q, want %q", receivedAuth, "Bearer my-secret-token")
	}

	if query.Viewer.ID != "test-id" {
		t.Errorf("Viewer.ID = %q, want %q", query.Viewer.ID, "test-id")
	}
}

func TestQueryError(t *testing.T) {
	server := newMockServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"errors": []map[string]any{
				{"message": "something went wrong"},
			},
		})
	})
	defer server.Close()

	cfg := &config.Config{
		URL:         server.URL,
		AccessToken: "token",
	}

	c := New(cfg)

	var query struct {
		Viewer struct {
			ID string `graphql:"id"`
		} `graphql:"viewer"`
	}

	err := c.Query(context.Background(), &query, nil)
	if err == nil {
		t.Fatal("Query() should return error on GraphQL error")
	}
}

func TestMutate(t *testing.T) {
	server := newMockServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"createFinding": map[string]any{
					"finding": map[string]any{
						"id": "finding-1",
					},
				},
			},
		})
	})
	defer server.Close()

	cfg := &config.Config{
		URL:         server.URL,
		AccessToken: "token",
	}

	c := New(cfg)

	var mutation struct {
		CreateFinding struct {
			Finding *struct {
				ID string `json:"id"`
			} `json:"finding"`
		} `graphql:"createFinding(requestId: $requestId, input: $input)"`
	}

	err := c.Mutate(context.Background(), &mutation, map[string]any{
		"requestId": "1",
		"input":     map[string]any{"title": "test", "reporter": "test"},
	})
	if err != nil {
		t.Fatalf("Mutate() error: %v", err)
	}
}
