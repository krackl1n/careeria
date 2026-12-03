package config

import (
	"fmt"

	sharedconfig "github.com/krackl1n/careeria/config"
)

func Load() (Config, error) {
	if err := loadDotEnv(); err != nil {
		return Config{}, err
	}
	var cfg Config
	if err := sharedconfig.LoadEnv("CANDIDATE", &cfg); err != nil {
		return Config{}, fmt.Errorf("load candidate config: %w", err)
	}
	return cfg, nil
}
