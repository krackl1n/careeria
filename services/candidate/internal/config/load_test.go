package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func exampleEnvironment(t *testing.T) {
	t.Helper()
	data, err := os.ReadFile("../../../../.env.example")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		key, val, ok := strings.Cut(line, "=")
		if !ok || !strings.HasPrefix(key, "CANDIDATE_") {
			continue
		}
		if key == "CANDIDATE_AUTHORIZATION_STORE_ID" || key == "CANDIDATE_AUTHORIZATION_AUTHORIZATION_MODEL_ID" {
			val = "configured-model-id"
		}
		t.Setenv(key, val)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.work"), []byte(""), 0600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
}
func TestLoadEnvironment(t *testing.T) {
	exampleEnvironment(t)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Postgres.Connection.Database != "candidate" || cfg.Limits.Skills != 100 || len(cfg.Limits.ResumeMediaTypes) != 2 || cfg.FileClient.Target == "" {
		t.Fatalf("unexpected effective config: %+v", cfg.Limits)
	}
}
func TestInvalidDependenciesFailAtLoad(t *testing.T) {
	cases := []struct{ name, key, value string }{
		{"missing store", "CANDIDATE_AUTHORIZATION_STORE_ID", ""},
		{"invalid file transport", "CANDIDATE_FILE_CLIENT_INSECURE", "false"},
		{"missing password", "CANDIDATE_POSTGRES_CONNECTION_PASSWORD", ""},
		{"unbounded collection", "CANDIDATE_LIMITS_SKILLS", "101"},
		{"negative upload size", "CANDIDATE_LIMITS_RESUME_MAX_BYTES", "-1"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			exampleEnvironment(t)
			t.Setenv(c.key, c.value)
			if _, err := Load(); err == nil {
				t.Fatal("accepted invalid configuration")
			}
		})
	}
}
func TestDotEnvPreservesExportedEnvironment(t *testing.T) {
	dir := t.TempDir()
	nested := filepath.Join(dir, "services", "candidate")
	if err := os.MkdirAll(nested, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("CANDIDATE_DOTENV_TEST=from-file\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(nested)
	t.Setenv("CANDIDATE_DOTENV_TEST", "exported")
	if err := loadDotEnv(); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("CANDIDATE_DOTENV_TEST") != "exported" {
		t.Fatal("dotenv overwrote exported environment")
	}
	if err := os.Unsetenv("CANDIDATE_DOTENV_TEST"); err != nil {
		t.Fatal(err)
	}
	if err := loadDotEnv(); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("CANDIDATE_DOTENV_TEST") != "from-file" {
		t.Fatal("workspace .env was not loaded")
	}
}

func TestLoadDatabaseDoesNotRequireExternalServices(t *testing.T) {
	exampleEnvironment(t)
	t.Setenv("CANDIDATE_AUTHORIZATION_STORE_ID", "")
	t.Setenv("CANDIDATE_AUTHORIZATION_AUTHORIZATION_MODEL_ID", "")
	t.Setenv("CANDIDATE_FILE_CLIENT_TARGET", "")
	cfg, err := LoadDatabase()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Postgres.Connection.Database != "candidate" {
		t.Fatal("database config was not loaded")
	}
}
