package config

import (
	"fmt"
	"time"

	openfgaclient "github.com/krackl1n/careeria/authz/openfga/grpc"
	grpcclient "github.com/krackl1n/careeria/grpc/client"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	"github.com/krackl1n/careeria/logger"
	"github.com/krackl1n/careeria/metrics"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/company/internal/integrations/openfga"
	"github.com/krackl1n/careeria/shutdown"
	"github.com/krackl1n/careeria/tracing"
)

type Config struct {
	MigrationTimeout    time.Duration
	RequestTimeout      time.Duration
	Logger              logger.Config
	Metrics             metrics.Config
	Tracing             tracing.Config
	Postgres            postgres.Config
	GRPCServer          grpcserver.Config
	Shutdown            shutdown.Config
	Authorization       openfgaclient.Config
	AuthorizationClient grpcclient.Config
	AccessPolicy        openfga.Policy
}

func (c Config) Validate() error {
	if c.MigrationTimeout <= 0 {
		return fmt.Errorf("migration timeout must be positive")
	}

	if c.RequestTimeout <= 0 {
		return fmt.Errorf("request timeout must be positive")
	}

	if err := c.Logger.Validate(); err != nil {
		return fmt.Errorf("validate logger config: %w", err)
	}

	if err := c.Metrics.Validate(); err != nil {
		return fmt.Errorf("validate metrics config: %w", err)
	}

	if err := c.Tracing.Validate(); err != nil {
		return fmt.Errorf("validate tracing config: %w", err)
	}

	if err := c.Postgres.Validate(); err != nil {
		return fmt.Errorf("validate postgres config: %w", err)
	}

	if err := c.GRPCServer.Validate(); err != nil {
		return fmt.Errorf("validate grpc server config: %w", err)
	}

	if err := c.Shutdown.Validate(); err != nil {
		return fmt.Errorf("validate shutdown config: %w", err)
	}

	if err := c.Authorization.Validate(); err != nil {
		return fmt.Errorf("validate authorization config: %w", err)
	}

	if err := c.AuthorizationClient.Validate(); err != nil {
		return fmt.Errorf("validate authorization client config: %w", err)
	}

	if err := c.AccessPolicy.Validate(); err != nil {
		return fmt.Errorf("validate access policy: %w", err)
	}

	return nil
}
