package config

import (
	"fmt"
	"strings"
	"time"

	openfgaclient "github.com/krackl1n/careeria/authz/openfga/grpc"
	grpcclient "github.com/krackl1n/careeria/grpc/client"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	"github.com/krackl1n/careeria/kafka"
	"github.com/krackl1n/careeria/logger"
	"github.com/krackl1n/careeria/metrics"
	"github.com/krackl1n/careeria/outbox"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/company/internal/integrations/openfga"
	"github.com/krackl1n/careeria/shutdown"
	"github.com/krackl1n/careeria/tracing"
)

type Config struct {
	InvitationExpiryActor string
	EventsEnabled         bool
	EventsTopic           string
	KafkaProducer         kafka.ProducerConfig
	Outbox                outbox.Config
	OutboxLease           time.Duration
	OutboxRetryDelay      time.Duration
	MigrationTimeout      time.Duration
	RequestTimeout        time.Duration
	IntegrationTimeout    time.Duration
	IdentityClient        grpcclient.Config
	IdentityToken         string
	Logger                logger.Config
	Metrics               metrics.Config
	Tracing               tracing.Config
	Postgres              postgres.Config
	GRPCServer            grpcserver.Config
	Shutdown              shutdown.Config
	Authorization         openfgaclient.Config
	AuthorizationClient   grpcclient.Config
	AccessPolicy          openfga.Policy
}

func (c Config) Validate() error {
	if c.EventsEnabled {
		if strings.TrimSpace(c.EventsTopic) == "" || c.OutboxRetryDelay <= 0 {
			return fmt.Errorf("company topic and positive retry delay are required")
		}
		if err := c.KafkaProducer.Validate(); err != nil {
			return fmt.Errorf("validate company producer: %w", err)
		}
		if err := c.Outbox.Validate(); err != nil {
			return fmt.Errorf("validate company outbox: %w", err)
		}
		if c.OutboxLease/time.Duration(c.Outbox.BatchSize) <= c.Outbox.PublishTimeout {
			return fmt.Errorf("company outbox lease must cover the entire batch")
		}
	}

	if c.MigrationTimeout <= 0 {
		return fmt.Errorf("migration timeout must be positive")
	}

	if c.RequestTimeout <= 0 {
		return fmt.Errorf("request timeout must be positive")
	}
	if c.IntegrationTimeout <= 0 {
		return fmt.Errorf("identity integration timeout must be positive")
	}
	if c.IdentityToken == "" || strings.ContainsAny(c.IdentityToken, " \t\r\n") {
		return fmt.Errorf("identity directory service credential is required and must not contain whitespace")
	}
	if err := c.IdentityClient.Validate(); err != nil {
		return fmt.Errorf("validate identity gRPC client config: %w", err)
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
