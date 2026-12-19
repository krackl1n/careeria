package config

import (
	"fmt"
	"strings"
	"time"

	openfga "github.com/krackl1n/careeria/authz/openfga/grpc"
	grpcclient "github.com/krackl1n/careeria/grpc/client"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	sharedlogger "github.com/krackl1n/careeria/logger"
	sharedmetrics "github.com/krackl1n/careeria/metrics"
	sharedoutbox "github.com/krackl1n/careeria/outbox"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/hiring/internal/integrations/meeting"
	sharedshutdown "github.com/krackl1n/careeria/shutdown"
	sharedtracing "github.com/krackl1n/careeria/tracing"
)

type Config struct {
	LiveKit            meeting.LiveKitConfig
	IntegrationTimeout time.Duration
	CandidateClient    grpcclient.Config
	VacancyClient      grpcclient.Config
	CompanyClient      grpcclient.Config

	Authorization       openfga.Config
	AuthorizationClient grpcclient.Config
	AuthorizationTenant string
	MigrationTimeout    time.Duration
	Logger              sharedlogger.Config
	Metrics             sharedmetrics.Config
	Tracing             sharedtracing.Config
	Postgres            postgres.Config
	GRPCServer          grpcserver.Config
	Shutdown            sharedshutdown.Config
	Topic               string
	Outbox              sharedoutbox.Config
}

func (c Config) Validate() error {
	if err := c.LiveKit.Validate(); err != nil {
		return err
	}
	if c.IntegrationTimeout <= 0 {
		return fmt.Errorf("integration timeout must be positive")
	}
	if err := c.CandidateClient.Validate(); err != nil {
		return fmt.Errorf("validate candidate client: %w", err)
	}
	if err := c.VacancyClient.Validate(); err != nil {
		return fmt.Errorf("validate vacancy client: %w", err)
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
		return fmt.Errorf("validate gRPC server config: %w", err)
	}
	if err := c.Shutdown.Validate(); err != nil {
		return fmt.Errorf("validate shutdown config: %w", err)
	}
	if strings.TrimSpace(c.Topic) == "" {
		return fmt.Errorf("hiring topic is required")
	}
	if err := c.Outbox.Validate(); err != nil {
		return fmt.Errorf("validate outbox config: %w", err)
	}

	return nil
}
