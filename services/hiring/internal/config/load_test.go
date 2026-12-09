package config

import (
	"os"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	for _, tc := range []struct {
		name, key, value string
		valid            bool
	}{
		{name: "env", valid: true},
		{name: "empty postgres password", key: "HIRING_POSTGRES_CONNECTION_PASSWORD", valid: true},
		{name: "missing database", key: "HIRING_POSTGRES_CONNECTION_DATABASE"},
		{name: "invalid grpc transport", key: "HIRING_GRPC_SERVER_ADDR"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := os.ReadFile("../../../../.env.example")
			if err != nil {
				t.Fatal(err)
			}
			for _, line := range strings.Split(string(data), "\n") {
				key, value, ok := strings.Cut(line, "=")
				if ok && strings.HasPrefix(key, "HIRING_") {
					t.Setenv(key, value)
				}
			}
			if tc.key != "" {
				t.Setenv(tc.key, tc.value)
			}
			cfg, err := Load()
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, error=%v", tc.valid, err)
			}
			if err == nil && (cfg.Postgres.Connection.Database != "hiring" || cfg.GRPCServer.EnableHealth) {
				t.Fatal("env values lost")
			}
		})
	}
}
