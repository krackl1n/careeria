package config

import (
	"fmt"
	"os"
	"strings"

	sharedconfig "github.com/krackl1n/careeria/config"
)

func load(target sharedconfig.Validatable) error {
	file := strings.TrimSpace(os.Getenv("FILE_CONFIG_FILE"))
	if file == "" {
		file = "configs/config.yaml"
	}
	if err := sharedconfig.Load(
		sharedconfig.Options{
			File:      file,
			EnvPrefix: "FILE",
			EnvOnly: []string{
				"postgres.connection.host", "postgres.connection.user", "postgres.connection.password",
				"storage.endpoint", "storage.public_endpoint", "storage.access_key", "storage.secret_key",
				"antivirus.address", "service_identities", "tracing.endpoint",
			},
		},
		target,
	); err != nil {
		return fmt.Errorf("load file config: %w", err)
	}
	return nil
}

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

type migrationConfig Config

func (c migrationConfig) Validate() error {
	if c.MigrationTimeout <= 0 {
		return fmt.Errorf("migration timeout must be positive")
	}
	if err := c.Logger.Validate(); err != nil {
		return fmt.Errorf("migration logger: %w", err)
	}
	if err := c.Postgres.Validate(); err != nil {
		return fmt.Errorf("migration postgres: %w", err)
	}
	return nil
}
