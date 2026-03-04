package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveAndLoad(t *testing.T) {
	// Use a temp directory as home
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	cfg := &Config{
		URL:         "http://localhost:8080",
		AccessToken: "test-token-123",
	}

	if err := Save(cfg); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	// Verify file exists with correct permissions
	path := filepath.Join(tmpDir, configDirName, configFileName)
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("config file not found: %v", err)
	}
	if info.Mode().Perm() != 0600 {
		t.Errorf("config file permissions = %o, want 0600", info.Mode().Perm())
	}

	// Verify directory permissions
	dirInfo, err := os.Stat(filepath.Join(tmpDir, configDirName))
	if err != nil {
		t.Fatalf("config dir not found: %v", err)
	}
	if dirInfo.Mode().Perm() != 0700 {
		t.Errorf("config dir permissions = %o, want 0700", dirInfo.Mode().Perm())
	}

	loaded, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if loaded.URL != cfg.URL {
		t.Errorf("URL = %q, want %q", loaded.URL, cfg.URL)
	}
	if loaded.AccessToken != cfg.AccessToken {
		t.Errorf("AccessToken = %q, want %q", loaded.AccessToken, cfg.AccessToken)
	}
}

func TestLoadMissingFile(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	_, err := Load()
	if err == nil {
		t.Fatal("Load() should error when config doesn't exist")
	}
}

func TestLoadEmptyURL(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	dir := filepath.Join(tmpDir, configDirName)
	_ = os.MkdirAll(dir, 0700)

	cfg := Config{URL: "", AccessToken: "token"}
	data, _ := json.Marshal(cfg)
	_ = os.WriteFile(filepath.Join(dir, configFileName), data, 0600)

	_, err := Load()
	if err == nil {
		t.Fatal("Load() should error when URL is empty")
	}
}

func TestLoadEmptyToken(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	dir := filepath.Join(tmpDir, configDirName)
	_ = os.MkdirAll(dir, 0700)

	cfg := Config{URL: "http://localhost:8080", AccessToken: ""}
	data, _ := json.Marshal(cfg)
	_ = os.WriteFile(filepath.Join(dir, configFileName), data, 0600)

	_, err := Load()
	if err == nil {
		t.Fatal("Load() should error when token is empty")
	}
}
