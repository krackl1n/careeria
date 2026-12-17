package config

import (
	"fmt"
	"time"

	openfga "github.com/krackl1n/careeria/authz/openfga/grpc"
	grpcclient "github.com/krackl1n/careeria/grpc/client"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	"github.com/krackl1n/careeria/logger"
	"github.com/krackl1n/careeria/metrics"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/candidate/internal/integrations/cleanupretry"
	"github.com/krackl1n/careeria/shutdown"
)

type Config struct {
	MigrationTimeout time.Duration
	CleanupRetry     cleanupretry.Config
	Cleanup          struct {
		BatchSize int
		Lease     time.Duration
	}
	Logger              logger.Config
	GRPCServer          grpcserver.Config
	Shutdown            shutdown.Config
	Postgres            postgres.Config
	Metrics             metrics.Config
	Authorization       openfga.Config
	AuthorizationClient grpcclient.Config
	FileClient          grpcclient.Config
}

func (c Config) Validate() error {
	if c.MigrationTimeout <= 0 {
		return fmt.Errorf("migration timeout must be positive")
	}
	for _, check := range []struct {
		name     string
		validate func() error
	}{
		{
			"logger",
			c.Logger.Validate,
		},
		{
			"grpc server",
			c.GRPCServer.Validate,
		},
		{
			"shutdown",
			c.Shutdown.Validate,
		},
		{
			"postgres",
			c.Postgres.Validate,
		},
		{
			"metrics",
			c.Metrics.Validate,
		},
		{
			"authorization",
			c.Authorization.Validate,
		},
		{
			"authorization client",
			c.AuthorizationClient.Validate,
		},
		{
			"file client",
			c.FileClient.Validate,
		},
		{
			"cleanup retry",
			c.CleanupRetry.Validate,
		},
	} {
		if err := check.validate(); err != nil {
			return fmt.Errorf("validate %s config: %w", check.name, err)
		}
	}

	if c.Cleanup.BatchSize < 1 || c.Cleanup.BatchSize > 100 || c.Cleanup.Lease <= 0 {
		return fmt.Errorf("validate cleanup config: batch size must be between 1 and 100 and lease must be positive")
	}
	return nil
}
