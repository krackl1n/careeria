package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	for _, tt := range []struct {
		name     string
		override string
		key      string
		invalid  bool
	}{
		{name: "yaml"},
		{name: "missing identity credentials", key: "NOTIFICATION_IDENTITY_ENABLED", override: "true", invalid: true},
		{name: "env override", key: "NOTIFICATION_REQUEST_TIMEOUT", override: "3s"},
		{name: "invalid lease", key: "NOTIFICATION_DELIVERY_LEASE", override: "1s", invalid: true},
		{name: "empty sender list", key: "NOTIFICATION_ACCESS_POLICY_SENDERS", override: ""},
		{
			name:     "sender list",
			key:      "NOTIFICATION_ACCESS_POLICY_SENDERS",
			override: "8fb06bb0-d2ce-4aeb-99e2-ae83093ae01d,e16fbd01-c912-42b0-9a7a-f57acf31e334",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			path, err := filepath.Abs("../../configs/config.yaml")
			if err != nil {
				t.Fatal(err)
			}
			t.Setenv("NOTIFICATION_CONFIG_FILE", path)
			t.Setenv("NOTIFICATION_POSTGRES_CONNECTION_HOST", "127.0.0.1")
			t.Setenv("NOTIFICATION_POSTGRES_CONNECTION_USER", "postgres")
			if tt.key != "" {
				t.Setenv(tt.key, tt.override)
			}
			cfg, err := Load()
			if (err != nil) != tt.invalid {
				t.Fatalf("unexpected result %v", err)
			}
			if err == nil && tt.name == "env override" && cfg.RequestTimeout != 3*time.Second {
				t.Fatal("env did not override yaml")
			}
			if err == nil && tt.name == "sender list" && len(cfg.AccessPolicy.Senders) != 2 {
				t.Fatal("sender list did not decode")
			}
		})
	}
}

func TestLoadRejectsSecretsInYAML(t *testing.T) {
	for _, tt := range []struct {
		name string
		yaml string
	}{{"postgres", `postgres:
  connection:
    password: secret
`}, {"senders", `access_policy:
  senders: [8fb06bb0-d2ce-4aeb-99e2-ae83093ae01d]
`}} {
		t.Run(tt.name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "config.yaml")
			if err := os.WriteFile(file, []byte(tt.yaml), 0600); err != nil {
				t.Fatal(err)
			}
			t.Setenv("NOTIFICATION_CONFIG_FILE", file)
			if _, err := Load(); err == nil {
				t.Fatal("secret from yaml was accepted")
			}
		})
	}
}
