package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadMigration(t *testing.T) {
	for _, tc := range []struct {
		name    string
		key     string
		value   string
		invalid bool
	}{
		{name: "yaml and empty password"},
		{name: "env override", key: "FILE_MIGRATION_TIMEOUT", value: "3s"},
		{name: "invalid timeout", key: "FILE_MIGRATION_TIMEOUT", value: "0s", invalid: true},
		{name: "postgres override", key: "FILE_POSTGRES_CONNECTION_PORT", value: "55432"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path, err := filepath.Abs("../../configs/config.yaml")
			if err != nil {
				t.Fatal(err)
			}
			t.Setenv("FILE_CONFIG_FILE", path)
			t.Setenv("FILE_POSTGRES_CONNECTION_HOST", "127.0.0.1")
			t.Setenv("FILE_POSTGRES_CONNECTION_USER", "postgres")
			t.Setenv("FILE_POSTGRES_CONNECTION_PASSWORD", "")
			if tc.key != "" {
				t.Setenv(tc.key, tc.value)
			}
			cfg, err := LoadMigration()
			if (err != nil) != tc.invalid {
				t.Fatalf("error = %v, invalid = %v", err, tc.invalid)
			}
			if err != nil {
				return
			}
			if tc.key == "FILE_MIGRATION_TIMEOUT" && cfg.MigrationTimeout != 3*time.Second {
				t.Fatalf("timeout = %s", cfg.MigrationTimeout)
			}
			if tc.key == "FILE_POSTGRES_CONNECTION_PORT" && cfg.Postgres.Connection.Port != 55432 {
				t.Fatalf("port = %d", cfg.Postgres.Connection.Port)
			}
			if cfg.Postgres.Connection.Password != "" {
				t.Fatal("empty password was replaced")
			}
		})
	}
}

func TestLoadMigrationRejectsYAMLSecrets(t *testing.T) {
	for _, key := range []string{"host", "user", "password"} {
		t.Run(key, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "config.yaml")
			if err := os.WriteFile(file, []byte("postgres:\n  connection:\n    "+key+": test-secret\n"), 0600); err != nil {
				t.Fatal(err)
			}
			t.Setenv("FILE_CONFIG_FILE", file)
			_, err := LoadMigration()
			if err == nil || !strings.Contains(err.Error(), "postgres.connection."+key) {
				t.Fatalf("error = %v", err)
			}
			if strings.Contains(err.Error(), "test-secret") {
				t.Fatal("error exposes secret")
			}
		})
	}
}

func TestLoad(t *testing.T) {
	for _, tc := range []struct {
		name    string
		key     string
		value   string
		invalid bool
	}{
		{name: "runtime config"},
		{name: "missing storage password", key: "FILE_STORAGE_SECRET_KEY", value: "", invalid: true},
		{
			name:    "unregistered identity",
			key:     "FILE_SERVICE_IDENTITIES",
			value:   `{"unknown":"e16fbd01-c912-42b0-9a7a-f57acf31e334"}`,
			invalid: true,
		},
		{name: "invalid identity JSON", key: "FILE_SERVICE_IDENTITIES", value: "invalid", invalid: true},
		{name: "grace shorter than completion", key: "FILE_RETENTION_WRITE_GRACE", value: "1s", invalid: true},
		{name: "worker concurrency override", key: "FILE_WORKER_CONCURRENCY", value: "2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path, err := filepath.Abs("../../configs/config.yaml")
			if err != nil {
				t.Fatal(err)
			}
			t.Setenv("FILE_CONFIG_FILE", path)
			t.Setenv("FILE_POSTGRES_CONNECTION_HOST", "127.0.0.1")
			t.Setenv("FILE_POSTGRES_CONNECTION_USER", "postgres")
			t.Setenv("FILE_STORAGE_ENDPOINT", "127.0.0.1:9000")
			t.Setenv("FILE_STORAGE_PUBLIC_ENDPOINT", "127.0.0.1:9000")
			t.Setenv("FILE_STORAGE_ACCESS_KEY", "file")
			t.Setenv("FILE_STORAGE_SECRET_KEY", "test-secret")
			t.Setenv("FILE_ANTIVIRUS_ADDRESS", "127.0.0.1:3310")
			t.Setenv("FILE_SERVICE_IDENTITIES", `{"candidate":"e16fbd01-c912-42b0-9a7a-f57acf31e334"}`)
			if tc.key != "" {
				t.Setenv(tc.key, tc.value)
			}
			cfg, err := Load()
			if (err != nil) != tc.invalid {
				t.Fatalf("error = %v", err)
			}
			if err == nil {
				p, err := cfg.Purposes.ForPurpose("candidate_resume")
				if err != nil || len(p.AllowedMIMETypes) != 2 {
					t.Fatalf("purpose policy = %#v, %v", p, err)
				}
			}
		})
	}
}
