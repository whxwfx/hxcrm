package config

import (
	"os"
	"path/filepath"
	"testing"
)

const samplePostgresDSN = "postgres://postgres:pg@127.0.0.1:5432/db?sslmode=disable"

func writeEnv(t *testing.T, dir, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "config.env"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLoadRequiresPostgresDSN(t *testing.T) {
	dir := t.TempDir()
	writeEnv(t, dir, "SERVER_MODE=debug\n")
	if _, err := New(dir); err == nil {
		t.Fatal("expected missing dsn to fail")
	}
}

func TestLoadFromConfigEnv(t *testing.T) {
	dir := t.TempDir()
	writeEnv(t, dir, "SERVER_MODE=debug\nSERVER_PORT=18080\nDATABASE_DSN="+samplePostgresDSN+"\nCACHE_ENABLED=memory\nMQ_URL=memory\n")
	cfg, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.Port != 18080 {
		t.Fatalf("port = %d", cfg.Server.Port)
	}
	if cfg.Database.DSN != samplePostgresDSN {
		t.Fatalf("dsn = %q", cfg.Database.DSN)
	}
}

func TestDocsEnvironment(t *testing.T) {
	dir := t.TempDir()
	writeEnv(t, dir, "SERVER_MODE=debug\nDATABASE_DSN="+samplePostgresDSN+"\n")
	t.Setenv("DOCS_ENABLED", "true")
	cfg, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Docs == nil || !cfg.Docs.Enabled {
		t.Fatal("docs.enabled not loaded")
	}
}
