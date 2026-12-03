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

func TestLoadEnvironment(t *testing.T) {
	exampleEnvironment(t)
	var cfg config.Config
	err := sharedconfig.LoadEnv("CANDIDATE", &cfg)
	if err != nil {
		t.Fatal(err)
	}

	if cfg.Postgres.Connection.Database != "candidate" || cfg.Skills.MaxSkills != 100 || len(cfg.Limits.ResumeMediaTypes) != 2 || cfg.FileClient.Target == "" {
		t.Fatalf("unexpected effective config: %+v", cfg.Limits)
	}
}

func TestInvalidDependenciesFailAtLoad(t *testing.T) {
	cases := []struct {
		name  string
		key   string
		value string
	}{
		{"missing store", "CANDIDATE_AUTHORIZATION_STORE_ID", ""},
		{"invalid file transport", "CANDIDATE_FILE_CLIENT_INSECURE", "false"},
		{"nonpositive collection", "CANDIDATE_SKILLS_MAX_SKILLS", "0"},
		{"negative upload size", "CANDIDATE_LIMITS_RESUME_MAX_BYTES", "-1"},
		{"invalid media type", "CANDIDATE_LIMITS_RESUME_MEDIA_TYPES", "pdf"},
		{"duplicate media type", "CANDIDATE_LIMITS_RESUME_MEDIA_TYPES", "application/pdf,application/pdf"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			exampleEnvironment(t)
			t.Setenv(c.key, c.value)
			var cfg config.Config
			if err := sharedconfig.LoadEnv("CANDIDATE", &cfg); err == nil {
				t.Fatal("accepted invalid configuration")
			}
		})
	}
}

func TestEmptyPostgresPasswordUsesSharedValidation(t *testing.T) {
	exampleEnvironment(t)
	t.Setenv("CANDIDATE_POSTGRES_CONNECTION_PASSWORD", "")
	var cfg config.Config
	if err := sharedconfig.LoadEnv("CANDIDATE", &cfg); err != nil {
		t.Fatal(err)
	}
}
