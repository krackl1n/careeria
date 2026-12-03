package config

import (
	"fmt"

	sharedconfig "github.com/krackl1n/careeria/config"
	"github.com/krackl1n/careeria/logger"
	"github.com/krackl1n/careeria/postgres"
)

// DatabaseConfig allows migrations without unrelated OpenFGA/File dependencies.
type DatabaseConfig struct {
	Logger   logger.Config
	Postgres postgres.Config
}

func (c DatabaseConfig) Validate() error {
	if err := c.Logger.Validate(); err != nil {
		return err
	}
	if err := c.Postgres.Validate(); err != nil {
		return err
	}
	if c.Postgres.Connection.Password == "" {
		return fmt.Errorf("CANDIDATE_POSTGRES_CONNECTION_PASSWORD is required")
	}
	return nil
}
func LoadDatabase() (DatabaseConfig, error) {
	if err := loadDotEnv(); err != nil {
		return DatabaseConfig{}, err
	}
	var cfg DatabaseConfig
	if err := sharedconfig.LoadEnv("CANDIDATE", &cfg); err != nil {
		return DatabaseConfig{}, fmt.Errorf("load candidate database config: %w", err)
	}
	return cfg, nil
}
