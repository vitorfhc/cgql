package cmd

import (
	"github.com/vitorfhc/cgql/internal/client"
	"github.com/vitorfhc/cgql/internal/config"
)

func newClient() (*client.Client, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	return client.New(cfg), nil
}

func isJSON() bool {
	return outputFormat == "json"
}
