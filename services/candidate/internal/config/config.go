package config

import (
	"fmt"

	openfga "github.com/krackl1n/careeria/authz/openfga/grpc"
	grpcclient "github.com/krackl1n/careeria/grpc/client"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	"github.com/krackl1n/careeria/logger"
	"github.com/krackl1n/careeria/metrics"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/shutdown"
)

type Config struct {
	Logger              logger.Config
	GRPCServer          grpcserver.Config
	Shutdown            shutdown.Config
	Postgres            postgres.Config
	Metrics             metrics.Config
	Authorization       openfga.Config
	AuthorizationClient grpcclient.Config
	FileClient          grpcclient.Config
	Limits              Limits
}

func (c Config) Validate() error {
	for _, check := range []struct {
		name     string
		validate func() error
	}{
		{"logger", c.Logger.Validate}, {"grpc server", c.GRPCServer.Validate}, {"shutdown", c.Shutdown.Validate}, {"postgres", c.Postgres.Validate}, {"metrics", c.Metrics.Validate}, {"authorization", c.Authorization.Validate}, {"authorization client", c.AuthorizationClient.Validate}, {"file client", c.FileClient.Validate}, {"limits", c.Limits.Validate},
	} {
		if err := check.validate(); err != nil {
			return fmt.Errorf("validate %s config: %w", check.name, err)
		}
	}
	if c.Postgres.Connection.Password == "" {
		return fmt.Errorf("CANDIDATE_POSTGRES_CONNECTION_PASSWORD is required")
	}
	return nil
}
