package config

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	openfgaclient "github.com/krackl1n/careeria/authz/openfga/grpc"
	grpcclient "github.com/krackl1n/careeria/grpc/client"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	"github.com/krackl1n/careeria/logger"
	"github.com/krackl1n/careeria/metrics"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/assessment/internal/integrations/livekit"
	"github.com/krackl1n/careeria/services/assessment/internal/worker"
	"github.com/krackl1n/careeria/shutdown"
	"github.com/krackl1n/careeria/tracing"
)

type Config struct {
	MigrationTimeout    time.Duration
	RequestTimeout      time.Duration
	IntegrationTimeout  time.Duration
	Logger              logger.Config
	Metrics             metrics.Config
	Tracing             tracing.Config
	Postgres            postgres.Config
	GRPCServer          grpcserver.Config
	Shutdown            shutdown.Config
	Authorization       openfgaclient.Config
	AuthorizationClient grpcclient.Config
	TenantID            string
	IdentityClient      grpcclient.Config
	IdentityToken       string
	HiringClient        grpcclient.Config
	CandidateClient     grpcclient.Config
	VacancyClient       grpcclient.Config
	FileClient          grpcclient.Config
	ServiceIdentities   string
	RunnerClient        grpcclient.Config
	RunnerToken         string
	LiveKit             livekit.Config
	DefaultPageSize     int
	CreationAttempts    int
	Expiry              worker.Config
	RunnerWorker        worker.Config
	Runner              struct {
		Lease       time.Duration
		MaxAttempts int
		RetryBase   time.Duration
		RetryMax    time.Duration
	}
}

func (c Config) Validate() error {
	if err := migrationConfig(c).Validate(); err != nil {
		return err
	}

	for _, item := range []struct {
		name   string
		config interface{ Validate() error }
	}{
		{"gRPC server", c.GRPCServer},
		{"metrics", c.Metrics},
		{"tracing", c.Tracing},
		{"shutdown", c.Shutdown},
		{"authorization", c.Authorization},
		{"OpenFGA client", c.AuthorizationClient},
		{"Identity client", c.IdentityClient},
		{"Candidate client", c.CandidateClient},
		{"Hiring client", c.HiringClient},
		{"Vacancy client", c.VacancyClient},
		{"LiveKit", c.LiveKit},
		{"expiry worker", c.Expiry},
		{"runner worker", c.RunnerWorker},
	} {
		if err := item.config.Validate(); err != nil {
			return fmt.Errorf("validate %s config: %w", item.name, err)
		}
	}
	if strings.TrimSpace(c.TenantID) == "" || c.IdentityToken == "" || strings.ContainsAny(c.IdentityToken, " \r\n\t") {
		return fmt.Errorf("tenant ID and Identity directory token are required")
	}
	if c.RequestTimeout <= 0 || c.IntegrationTimeout <= 0 {
		return fmt.Errorf("request and integration timeouts must be positive")
	}
	if c.CreationAttempts < 1 {
		return fmt.Errorf("creation attempts must be positive")
	}
	if c.DefaultPageSize < 1 || c.DefaultPageSize > 100 {
		return fmt.Errorf("default page size must be within 1..100")
	}
	if c.Runner.MaxAttempts < 1 || c.Runner.RetryBase <= 0 || c.Runner.RetryMax < c.Runner.RetryBase {
		return fmt.Errorf("invalid runner attempts or retry intervals")
	}
	if c.Runner.Lease <= c.RunnerWorker.OperationTimeout {
		return fmt.Errorf("runner lease must exceed worker timeout")
	}
	if !c.RunnerEnabled() {
		if c.RunnerToken != "" {
			return fmt.Errorf("runner target is required when a runner token is configured")
		}
		return nil
	}
	if c.RunnerToken == "" || strings.ContainsAny(c.RunnerToken, " \r\n\t") {
		return fmt.Errorf("runner service token is required")
	}
	if err := c.RunnerClient.Validate(); err != nil {
		return fmt.Errorf("runner client: %w", err)
	}
	if err := c.FileClient.Validate(); err != nil {
		return fmt.Errorf("file client: %w", err)
	}
	_, err := c.ServicePrincipal()
	return err
}

func (c Config) RunnerEnabled() bool {
	return strings.TrimSpace(c.RunnerClient.Target) != ""
}

func (c Config) ServicePrincipal() (uuid.UUID, error) {
	var ids map[string]uuid.UUID
	if err := json.Unmarshal([]byte(c.ServiceIdentities), &ids); err != nil {
		return uuid.Nil, fmt.Errorf("decode service identities: %w", err)
	}
	seen := make(map[uuid.UUID]bool, len(ids))
	for name, id := range ids {
		if strings.TrimSpace(name) != name || name == "" || id == uuid.Nil || seen[id] {
			return uuid.Nil, fmt.Errorf("service identities must have unique nonzero UUIDs and canonical names")
		}
		seen[id] = true
	}
	id := ids["assessment"]
	if id == uuid.Nil {
		return uuid.Nil, fmt.Errorf("assessment service identity is required")
	}
	return id, nil
}
