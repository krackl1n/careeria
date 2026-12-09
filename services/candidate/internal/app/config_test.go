package app_test

import (
	"os"
	"strings"
	"testing"

	sharedconfig "github.com/krackl1n/careeria/config"
	"github.com/krackl1n/careeria/services/candidate/internal/config"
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
}

func TestLoadEnv(t *testing.T) {
	for _, tc := range []struct {
		name  string
		key   string
		value string
		valid bool
	}{
		{
			name:  "configured environment",
			valid: true,
		},
		{
			name:  "empty postgres password",
			key:   "CANDIDATE_POSTGRES_CONNECTION_PASSWORD",
			valid: true,
		},
		{
			name: "missing store",
			key:  "CANDIDATE_AUTHORIZATION_STORE_ID",
		},
		{
			name:  "invalid file transport",
			key:   "CANDIDATE_FILE_CLIENT_INSECURE",
			value: "false",
		},
		{
			name:  "invalid cleanup batch",
			key:   "CANDIDATE_CLEANUP_BATCH_SIZE",
			value: "0",
		},
		{
			name:  "invalid cleanup lease",
			key:   "CANDIDATE_CLEANUP_LEASE",
			value: "0s",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			exampleEnvironment(t)
			if tc.key != "" {
				t.Setenv(tc.key, tc.value)
			}
			var cfg config.Config
			err := sharedconfig.LoadEnv("CANDIDATE", &cfg)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, error=%v", tc.valid, err)
			}
			if err == nil && (cfg.Postgres.Connection.Database != "candidate" || cfg.FileClient.Target == "") {
				t.Fatal("environment settings lost")
			}
		})
	}
}
