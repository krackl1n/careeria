package config

import (
	"fmt"
	"os"
	"strings"

	sharedconfig "github.com/krackl1n/careeria/config"
)

const (
	envPrefix     = "ASSESSMENT"
	configFileEnv = "ASSESSMENT_CONFIG_FILE"
	defaultFile   = "configs/config.yaml"
)

func Load() (Config, error) {
	var cfg Config
	if err := load(&cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func LoadMigration() (Config, error) {
	var cfg migrationConfig
	if err := load(&cfg); err != nil {
		return Config{}, err
	}

	return Config(cfg), nil
}

func load(target sharedconfig.Validatable) error {
	file := strings.TrimSpace(os.Getenv(configFileEnv))
	if file == "" {
		file = defaultFile
	}

	if err := sharedconfig.Load(sharedconfig.Options{
		File:      file,
		EnvPrefix: envPrefix,
		EnvOnly: []string{
			"postgres.connection.host",
			"postgres.connection.user",
			"postgres.connection.password",
			"tracing.endpoint",
			"authorization_client.target",
			"authorization.store_id",
			"authorization.authorization_model_id",
			"identity_client.target",
			"hiring_client.target",
			"candidate_client.target",
			"vacancy_client.target",
			"file_client.target",
			"runner_client.target",
			"runner_token",
			"live_kit.api_url",
			"live_kit.public_url",
			"live_kit.api_key",
			"live_kit.api_secret",
			"identity_token",
			"service_identities",
		},
	}, target); err != nil {
		return fmt.Errorf("load assessment config: %w", err)
	}

	return nil
}

type migrationConfig Config

func (c migrationConfig) Validate() error {
	if err := c.Logger.Validate(); err != nil {
		return fmt.Errorf("validate logger config: %w", err)
	}

	if err := c.Postgres.Validate(); err != nil {
		return fmt.Errorf("validate postgres config: %w", err)
	}

	if c.MigrationTimeout <= 0 {
		return fmt.Errorf("migration timeout must be positive")
	}

	return nil
}
