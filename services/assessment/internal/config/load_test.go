package config

import (
	"strings"
	"testing"
	"time"
)

func databaseEnv(t *testing.T) {
	t.Helper()
	t.Setenv(configFileEnv, "../../configs/config.yaml")
	t.Setenv("ASSESSMENT_POSTGRES_CONNECTION_HOST", "127.0.0.1")
	t.Setenv("ASSESSMENT_POSTGRES_CONNECTION_USER", "postgres")
	t.Setenv("ASSESSMENT_POSTGRES_CONNECTION_PORT", "15432")
	t.Setenv("ASSESSMENT_POSTGRES_CONNECTION_DATABASE", "assessment_test")
	t.Setenv("ASSESSMENT_MIGRATION_TIMEOUT", "20s")
}

func TestLoadMigration(t *testing.T) {
	for _, tc := range []struct {
		name    string
		timeout string
		fail    bool
	}{
		{name: "only database settings", timeout: "20s"},
		{name: "invalid timeout", timeout: "0s", fail: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			databaseEnv(t)
			t.Setenv("ASSESSMENT_MIGRATION_TIMEOUT", tc.timeout)
			t.Setenv("ASSESSMENT_RUNNER_CLIENT_TARGET", "")
			t.Setenv("ASSESSMENT_IDENTITY_TOKEN", "")
			cfg, err := LoadMigration()
			if (err != nil) != tc.fail {
				t.Fatalf("migration config: %v", err)
			}
			if !tc.fail && (cfg.Postgres.Connection.Port != 15432 || cfg.Postgres.Connection.Database != "assessment_test" || cfg.MigrationTimeout != 20*time.Second) {
				t.Fatal("migration environment ignored")
			}
		})
	}
}

func TestLoad(t *testing.T) {
	for _, tc := range []struct {
		name   string
		target string
		token  string
		fail   bool
	}{
		{name: "no runner endpoint"},
		{name: "authenticated runner", target: "runner:52000", token: "test"},
		{name: "token without endpoint", token: "test", fail: true},
		{name: "endpoint without token", target: "runner:52000", fail: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			databaseEnv(t)
			for _, name := range []string{"AUTHORIZATION", "IDENTITY", "CANDIDATE", "HIRING", "VACANCY", "FILE"} {
				t.Setenv("ASSESSMENT_"+name+"_CLIENT_TARGET", strings.ToLower(name)+":50000")
			}
			for key, value := range map[string]string{
				"AUTHORIZATION_STORE_ID": "store", "AUTHORIZATION_AUTHORIZATION_MODEL_ID": "model",
				"LIVE_KIT_API_URL": "http://livekit:7880", "LIVE_KIT_PUBLIC_URL": "ws://localhost:7880",
				"LIVE_KIT_API_SECRET": strings.Repeat("x", 32), "LIVE_KIT_API_KEY": "test",
				"IDENTITY_TOKEN": "identity", "RUNNER_TOKEN": tc.token, "RUNNER_CLIENT_TARGET": tc.target,
				"SERVICE_IDENTITIES":       `{"assessment":"d270f21b-df38-47aa-b376-95843bb743e3"}`,
				"RUNNER_WORKER_BATCH_SIZE": "7", "RUNNER_CLIENT_USER_AGENT": "test-runner",
			} {
				t.Setenv("ASSESSMENT_"+key, value)
			}
			cfg, err := Load()
			if (err != nil) != tc.fail {
				t.Fatalf("load config: %v", err)
			}
			if !tc.fail && (cfg.RunnerEnabled() != (tc.target != "") || cfg.RunnerWorker.BatchSize != 7 || cfg.RunnerClient.UserAgent != "test-runner" || cfg.CandidateClient.UserAgent != "careeria-assessment") {
				t.Fatal("client configuration overrides were not isolated")
			}
		})
	}
}
