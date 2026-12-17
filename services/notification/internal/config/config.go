package config

import (
	"fmt"
	"time"

	grpcclient "github.com/krackl1n/careeria/grpc/client"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	"github.com/krackl1n/careeria/logger"
	"github.com/krackl1n/careeria/metrics"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/notification/internal/domain/policy"
	"github.com/krackl1n/careeria/services/notification/internal/integrations/authorization"
	"github.com/krackl1n/careeria/services/notification/internal/integrations/email"
	"github.com/krackl1n/careeria/services/notification/internal/integrations/events"
	identityclient "github.com/krackl1n/careeria/services/notification/internal/integrations/identity"
	"github.com/krackl1n/careeria/services/notification/internal/integrations/render"
	"github.com/krackl1n/careeria/services/notification/internal/integrations/stream"
	"github.com/krackl1n/careeria/services/notification/internal/worker"
	"github.com/krackl1n/careeria/shutdown"
	"github.com/krackl1n/careeria/tracing"
)

type Config struct {
	SMTP             email.Config
	Identity         identityclient.Config
	IdentityClient   grpcclient.Config
	MigrationTimeout time.Duration
	RequestTimeout   time.Duration
	ResyncInterval   time.Duration
	RetryBase        time.Duration
	RetryMax         time.Duration
	Logger           logger.Config
	Metrics          metrics.Config
	Tracing          tracing.Config
	Postgres         postgres.Config
	GRPCServer       grpcserver.Config
	Shutdown         shutdown.Config
	Delivery         policy.Delivery
	Worker           worker.Config
	AccessPolicy     authorization.Config
	Render           render.Config
	Stream           stream.Config
	Events           events.Config
}

func (c Config) Validate() error {
	if c.MigrationTimeout <= 0 || c.RequestTimeout <= 0 || c.ResyncInterval <= 0 || c.RetryBase <= 0 || c.RetryMax < c.RetryBase {
		return fmt.Errorf("notification timeouts, intervals and backoff bounds are invalid")
	}
	for _, item := range []struct {
		name  string
		value interface{ Validate() error }
	}{
		{"identity", c.Identity},
		{"smtp", c.SMTP},
		{"logger", c.Logger},
		{"metrics", c.Metrics},
		{"tracing", c.Tracing},
		{"postgres", c.Postgres},
		{"grpc", c.GRPCServer},
		{"shutdown", c.Shutdown},
		{"delivery", c.Delivery},
		{"worker", c.Worker},
		{"access policy", c.AccessPolicy},
		{"render", c.Render},
		{"stream", c.Stream},
		{"events", c.Events},
	} {
		if err := item.value.Validate(); err != nil {
			return fmt.Errorf("validate notification %s: %w", item.name, err)
		}
	}
	if c.SMTP.Enabled && (!c.Identity.Enabled || c.SMTP.Timeout+c.Identity.Timeout >= c.Worker.OperationTimeout) {
		return fmt.Errorf("email delivery requires Identity and time for both network calls within the worker timeout")
	}
	if c.Identity.Enabled {
		if err := c.IdentityClient.Validate(); err != nil {
			return fmt.Errorf("validate identity client: %w", err)
		}
	}
	if c.Postgres.MaxConns < 2 {
		return fmt.Errorf("notification postgres needs at least two connections including the stream listener")
	}
	if c.Worker.OperationTimeout >= c.Delivery.Lease {
		return fmt.Errorf("notification worker timeout must be shorter than its lease")
	}
	return nil
}
