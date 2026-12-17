package config

import (
	"fmt"
	"time"

	openfgagrpc "github.com/krackl1n/careeria/authz/openfga/grpc"
	grpcclient "github.com/krackl1n/careeria/grpc/client"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	"github.com/krackl1n/careeria/logger"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/shutdown"
)

type Config struct {
	IntegrationTimeout time.Duration
	CompanyClient      grpcclient.Config

	MigrationTimeout    time.Duration
	Logger              logger.Config
	GRPCServer          grpcserver.Config
	Shutdown            shutdown.Config
	Postgres            postgres.Config
	Authorization       openfgagrpc.Config
	AuthorizationClient grpcclient.Config
}

func (c Config) Validate() error {
	if c.IntegrationTimeout <= 0 {
		return fmt.Errorf("integration timeout must be positive")
	}
	if err := c.CompanyClient.Validate(); err != nil {
		return fmt.Errorf("validate company client: %w", err)
	}

	if c.MigrationTimeout <= 0 {
		return fmt.Errorf("migration timeout must be positive")
	}
	if err := c.Logger.Validate(); err != nil {
		return fmt.Errorf("validate logger config: %w", err)
	}

	if err := c.GRPCServer.Validate(); err != nil {
		return fmt.Errorf("validate gRPC server config: %w", err)
	}

	if err := c.Shutdown.Validate(); err != nil {
		return fmt.Errorf("validate shutdown config: %w", err)
	}

	if err := c.Postgres.Validate(); err != nil {
		return fmt.Errorf("validate postgres config: %w", err)
	}

	if err := c.Authorization.Validate(); err != nil {
		return fmt.Errorf("validate authorization config: %w", err)
	}

	if err := c.AuthorizationClient.Validate(); err != nil {
		return fmt.Errorf("validate authorization client config: %w", err)
	}

	return nil
}
