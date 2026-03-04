package client

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	graphql "github.com/hasura/go-graphql-client"
	"github.com/vitorfhc/cgql/internal/config"
)

type Client struct {
	gql *graphql.Client
	cfg *config.Config
}

type authTransport struct {
	token string
	base  http.RoundTripper
}

func (t *authTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Set("Authorization", "Bearer "+t.token)
	return t.base.RoundTrip(req)
}

func New(cfg *config.Config) *Client {
	httpClient := &http.Client{
		Transport: &authTransport{
			token: cfg.AccessToken,
			base:  http.DefaultTransport,
		},
	}

	endpoint := fmt.Sprintf("%s/graphql", cfg.URL)
	slog.Debug("creating GraphQL client", "endpoint", endpoint)

	gql := graphql.NewClient(endpoint, httpClient)

	return &Client{
		gql: gql,
		cfg: cfg,
	}
}

func (c *Client) Query(ctx context.Context, q interface{}, variables map[string]interface{}) error {
	slog.Debug("executing GraphQL query", "query_type", fmt.Sprintf("%T", q))
	err := c.gql.Query(ctx, q, variables)
	if err != nil {
		slog.Error("GraphQL query failed", "error", err)
		return fmt.Errorf("GraphQL query: %w", err)
	}
	return nil
}

func (c *Client) Mutate(ctx context.Context, m interface{}, variables map[string]interface{}) error {
	slog.Debug("executing GraphQL mutation", "mutation_type", fmt.Sprintf("%T", m))
	err := c.gql.Mutate(ctx, m, variables)
	if err != nil {
		slog.Error("GraphQL mutation failed", "error", err)
		return fmt.Errorf("GraphQL mutation: %w", err)
	}
	return nil
}
