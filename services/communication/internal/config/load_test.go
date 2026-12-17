package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func configEnv(t *testing.T) {
	t.Helper()
	file, err := filepath.Abs("../../configs/config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for key, value := range map[string]string{
		"COMMUNICATION_CONFIG_FILE":                          file,
		"COMMUNICATION_POSTGRES_CONNECTION_HOST":             "127.0.0.1",
		"COMMUNICATION_POSTGRES_CONNECTION_USER":             "postgres",
		"COMMUNICATION_POSTGRES_CONNECTION_PASSWORD":         "",
		"COMMUNICATION_AUTHORIZATION_CLIENT_TARGET":          "localhost:8081",
		"COMMUNICATION_AUTHORIZATION_STORE_ID":               "01ARZ3NDEKTSV4RRFFQ69G5FAV",
		"COMMUNICATION_AUTHORIZATION_AUTHORIZATION_MODEL_ID": "01ARZ3NDEKTSV4RRFFQ69G5FAV",
		"COMMUNICATION_IDENTITY_CLIENT_TARGET":               "localhost:50052",
		"COMMUNICATION_HIRING_CLIENT_TARGET":                 "localhost:50053",
		"COMMUNICATION_FILE_CLIENT_TARGET":                   "localhost:50056",
		"COMMUNICATION_IDENTITY_TOKEN":                       "test-directory-secret",
		"COMMUNICATION_SERVICE_IDENTITIES":                   `{"communication":"11111111-1111-4111-8111-111111111111"}`,
	} {
		t.Setenv(key, value)
	}
}

func TestLoad(t *testing.T) {
	for _, tc := range []struct {
		name      string
		env       map[string]string
		wantError bool
	}{
		{name: "YAML settings and environment secrets"},
		{name: "environment overrides", env: map[string]string{"COMMUNICATION_REQUEST_TIMEOUT": "3s", "COMMUNICATION_POSTGRES_CONNECTION_PORT": "6543", "COMMUNICATION_MESSAGING_MAX_TEXT_RUNES": "1200"}},
		{name: "invalid worker interval", env: map[string]string{"COMMUNICATION_WORKER_POLL_INTERVAL": "0s"}, wantError: true},
		{name: "missing service principal", env: map[string]string{"COMMUNICATION_SERVICE_IDENTITIES": "{}"}, wantError: true},
		{name: "invalid secret", env: map[string]string{"COMMUNICATION_IDENTITY_TOKEN": "bad token"}, wantError: true},
		{name: "missing file target", env: map[string]string{"COMMUNICATION_FILE_CLIENT_TARGET": ""}, wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			configEnv(t)
			for key, value := range tc.env {
				t.Setenv(key, value)
			}
			cfg, err := Load()
			if (err != nil) != tc.wantError {
				t.Fatalf("Load error: %v", err)
			}
			if err != nil {
				return
			}
			if cfg.GRPCServer.Addr != ":50059" || cfg.Postgres.Connection.Database != "communication" || cfg.Messaging.EditWindow != 24*time.Hour {
				t.Fatal("YAML defaults were lost")
			}
			if tc.name == "environment overrides" && (cfg.RequestTimeout != 3*time.Second || cfg.Postgres.Connection.Port != 6543 || cfg.Messaging.MaxTextRunes != 1200) {
				t.Fatal("environment overrides were ignored")
			}
		})
	}
}

func TestLoadMigration(t *testing.T) {
	for _, tc := range []struct {
		name      string
		timeout   string
		wantError bool
	}{{"without integrations", "1m", false}, {"invalid timeout", "0s", true}} {
		t.Run(tc.name, func(t *testing.T) {
			configEnv(t)
			for _, key := range []string{"COMMUNICATION_IDENTITY_TOKEN", "COMMUNICATION_SERVICE_IDENTITIES", "COMMUNICATION_IDENTITY_CLIENT_TARGET", "COMMUNICATION_HIRING_CLIENT_TARGET", "COMMUNICATION_FILE_CLIENT_TARGET", "COMMUNICATION_AUTHORIZATION_STORE_ID", "COMMUNICATION_AUTHORIZATION_AUTHORIZATION_MODEL_ID", "COMMUNICATION_AUTHORIZATION_CLIENT_TARGET"} {
				t.Setenv(key, "")
			}
			t.Setenv("COMMUNICATION_MIGRATION_TIMEOUT", tc.timeout)
			_, err := LoadMigration()
			if (err != nil) != tc.wantError {
				t.Fatalf("LoadMigration: %v", err)
			}
		})
	}
}

func TestLoadEnvOnly(t *testing.T) {
	for _, key := range []string{"identity_token", "service_identities", "identity_client.target", "postgres.connection.host"} {
		t.Run(key, func(t *testing.T) {
			configEnv(t)
			raw, err := os.ReadFile(os.Getenv(configFileEnv))
			if err != nil {
				t.Fatal(err)
			}
			if key == "postgres.connection.host" {
				raw = []byte(strings.Replace(string(raw), "  connection:\n", "  connection:\n    host: forbidden\n", 1))
			} else if strings.Contains(key, ".") {
				raw = []byte(strings.Replace(string(raw), "identity_client:\n", "identity_client:\n  target: forbidden\n", 1))
			} else {
				raw = append(raw, []byte("\n"+key+": forbidden\n")...)
			}
			path := filepath.Join(t.TempDir(), "config.yaml")
			if err := os.WriteFile(path, raw, 0600); err != nil {
				t.Fatal(err)
			}
			t.Setenv(configFileEnv, path)
			_, err = Load()
			if err == nil || !strings.Contains(err.Error(), "must not be present in YAML") {
				t.Fatalf("expected env-only rejection: %v", err)
			}
		})
	}
}
