package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func environment(t *testing.T) string {
	t.Helper()
	for _, entry := range os.Environ() {
		key, value, _ := strings.Cut(entry, "=")
		if !strings.HasPrefix(key, "COMPANY_") {
			continue
		}
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Setenv(key, value) })
	}
	file, err := filepath.Abs("../../configs/config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(configFileEnv, file)
	t.Setenv("COMPANY_POSTGRES_CONNECTION_HOST", "database.internal")
	t.Setenv("COMPANY_POSTGRES_CONNECTION_USER", "app")
	t.Setenv("COMPANY_POSTGRES_CONNECTION_PASSWORD", "test-secret")

	t.Setenv("COMPANY_IDENTITY_CLIENT_TARGET", "identity.internal:50052")
	t.Setenv("COMPANY_IDENTITY_TOKEN", "directory-test-credential")
	t.Setenv("COMPANY_AUTHORIZATION_CLIENT_TARGET", "openfga.internal:8081")
	t.Setenv("COMPANY_AUTHORIZATION_STORE_ID", "store")
	t.Setenv("COMPANY_AUTHORIZATION_AUTHORIZATION_MODEL_ID", "model")
	return file
}

func TestLoad(t *testing.T) {
	for _, tc := range []struct {
		name  string
		key   string
		value string
		valid bool
	}{
		{name: "YAML defaults", valid: true},
		{name: "timeout override", key: "COMPANY_SHUTDOWN_TIMEOUT", value: "30s", valid: true},
		{name: "port override", key: "COMPANY_POSTGRES_CONNECTION_PORT", value: "5544", valid: true},
		{name: "boolean override", key: "COMPANY_GRPC_SERVER_ENABLE_REFLECTION", value: "true", valid: true},
		{
			name:  "empty password permitted",
			key:   "COMPANY_POSTGRES_CONNECTION_PASSWORD",
			value: "",
			valid: true,
		},
		{name: "request timeout override", key: "COMPANY_REQUEST_TIMEOUT", value: "45s", valid: true},
		{name: "empty identity target", key: "COMPANY_IDENTITY_CLIENT_TARGET", value: ""},
		{name: "empty identity credential", key: "COMPANY_IDENTITY_TOKEN", value: ""},
		{name: "invalid identity credential", key: "COMPANY_IDENTITY_TOKEN", value: "two tokens"},
		{name: "invalid integration timeout", key: "COMPANY_INTEGRATION_TIMEOUT", value: "0s"},
		{name: "invalid request timeout", key: "COMPANY_REQUEST_TIMEOUT", value: "0s"},
		{
			name:  "role policy override",
			key:   "COMPANY_ACCESS_POLICY_UPDATE_COMPANY_ROLES",
			value: "OWNER,ADMIN",
			valid: true,
		},
		{name: "invalid duration", key: "COMPANY_SHUTDOWN_TIMEOUT", value: "invalid"},
		{name: "invalid port", key: "COMPANY_POSTGRES_CONNECTION_PORT", value: "0"},
		{name: "empty override wins", key: "COMPANY_GRPC_SERVER_ADDR", value: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			environment(t)
			if tc.key != "" {
				t.Setenv(tc.key, tc.value)
			}
			cfg, err := Load()
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, error=%v", tc.valid, err)
			}
			if err != nil {
				return
			}
			if cfg.Postgres.Connection.Host != "database.internal" || cfg.Postgres.Connection.Database != "company" || cfg.Postgres.MaxConns != 10 {
				t.Fatal("YAML and environment were not merged")
			}
			if tc.key == "COMPANY_REQUEST_TIMEOUT" && cfg.RequestTimeout != 45*time.Second {
				t.Fatal("request timeout override was lost")
			}
			if tc.key == "COMPANY_ACCESS_POLICY_UPDATE_COMPANY_ROLES" && len(cfg.AccessPolicy.UpdateCompany.Roles) != 2 {
				t.Fatal("role policy override was lost")
			}
			wantTimeout := 15 * time.Second
			if tc.key == "COMPANY_SHUTDOWN_TIMEOUT" {
				wantTimeout = 30 * time.Second
			}
			if cfg.Shutdown.Timeout != wantTimeout {
				t.Fatal("timeout override was lost")
			}
			wantPort := 5432
			if tc.key == "COMPANY_POSTGRES_CONNECTION_PORT" {
				wantPort = 5544
			}
			if cfg.Postgres.Connection.Port != wantPort {
				t.Fatal("port override was lost")
			}
			if cfg.GRPCServer.EnableReflection != (tc.key == "COMPANY_GRPC_SERVER_ENABLE_REFLECTION") {
				t.Fatal("boolean override was lost")
			}
		})
	}
}

func TestLoadConfigFile(t *testing.T) {
	for _, tc := range []struct {
		name  string
		mode  string
		valid bool
	}{
		{"default path", "default", true},
		{"selected file", "selected", true},
		{"missing file", "missing", false},
		{"password in YAML", "secret", false},
		{"host in YAML", "host", false},
		{"identity token in YAML", "identity_token", false},
		{"identity target in YAML", "identity_target", false},
		{"unknown field", "unknown", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file := environment(t)
			if tc.mode == "default" {
				t.Chdir("../..")
				t.Setenv(configFileEnv, "")
			} else {
				data, err := os.ReadFile(file)
				if err != nil {
					t.Fatal(err)
				}
				text := string(data)
				switch tc.mode {
				case "selected":
					text = strings.Replace(text, "level: info", "level: debug", 1)
				case "secret":
					text = strings.Replace(text, "    port: 5432", "    password: forbidden-in-yaml\n    port: 5432", 1)
				case "host":
					text = strings.Replace(text, "    port: 5432", "    host: forbidden.internal\n    port: 5432", 1)
				case "identity_token":
					text += "\nidentity_token: forbidden-credential\n"
				case "identity_target":
					text = strings.Replace(text, "identity_client:", "identity_client:\n  target: forbidden.internal:50052", 1)
				case "unknown":
					text += "\nunknown_config_key: 10\n"
				}
				selected := filepath.Join(t.TempDir(), "config.yaml")
				if tc.mode != "missing" {
					if err := os.WriteFile(selected, []byte(text), 0600); err != nil {
						t.Fatal(err)
					}
				}
				t.Setenv(configFileEnv, selected)
			}
			cfg, err := Load()
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, error=%v", tc.valid, err)
			}
			if tc.mode == "selected" && err == nil && cfg.Logger.Level != "debug" {
				t.Fatal("selected YAML file was ignored")
			}
			if (tc.mode == "secret" || tc.mode == "host" || tc.mode == "identity_token" || tc.mode == "identity_target") && (err == nil || !strings.Contains(err.Error(), "must not be present in YAML")) {
				t.Fatalf("env-only policy not enforced: %v", err)
			}
		})
	}
}

func TestLoadMigration(t *testing.T) {
	for _, tc := range []struct {
		name  string
		key   string
		value string
		valid bool
	}{
		{name: "database only", valid: true},
		{name: "missing database host", key: "COMPANY_POSTGRES_CONNECTION_HOST", value: ""},
		{name: "invalid migration timeout", key: "COMPANY_MIGRATION_TIMEOUT", value: "0s"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			environment(t)
			t.Setenv("COMPANY_IDENTITY_CLIENT_TARGET", "")
			t.Setenv("COMPANY_IDENTITY_TOKEN", "")
			t.Setenv("COMPANY_AUTHORIZATION_STORE_ID", "")
			t.Setenv("COMPANY_AUTHORIZATION_AUTHORIZATION_MODEL_ID", "")
			t.Setenv("COMPANY_AUTHORIZATION_CLIENT_TARGET", "")

			if tc.key != "" {
				t.Setenv(tc.key, tc.value)
			}
			cfg, err := LoadMigration()
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v,error=%v", tc.valid, err)
			}
			if err == nil && (cfg.Postgres.Connection.Database != "company" || cfg.MigrationTimeout != time.Minute) {
				t.Fatal("migration config was lost")
			}
		})
	}
}
