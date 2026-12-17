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
	"github.com/krackl1n/careeria/services/communication/internal/domain/policy"
	"github.com/krackl1n/careeria/services/communication/internal/integrations/cleanupretry"
	"github.com/krackl1n/careeria/services/communication/internal/integrations/openfga"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/attachmentcleanup"
	"github.com/krackl1n/careeria/services/communication/internal/usecase/sendrecovery"
	"github.com/krackl1n/careeria/services/communication/internal/worker"
	"github.com/krackl1n/careeria/shutdown"
	"github.com/krackl1n/careeria/tracing"
)

type Config struct {
	Worker              worker.Config
	Cleanup             attachmentcleanup.Config
	CleanupRetry        cleanupretry.Config
	SendRecovery        sendrecovery.Config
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
	IdentityClient      grpcclient.Config
	HiringClient        grpcclient.Config
	FileClient          grpcclient.Config
	IdentityToken       string
	ServiceIdentities   string
	IntegrationTimeout  time.Duration
	FileAttempts        int
	FileRetryDelay      time.Duration
	DefaultPageSize     int
	CreationAttempts    int
	Conversation        policy.Conversation
	Messaging           policy.Messaging
}

func (c Config) Validate() error {
	if _, err := c.ServicePrincipal(); err != nil {
		return err
	}
	for name, validator := range map[string]interface{ Validate() error }{"worker": c.Worker, "cleanup": c.Cleanup, "cleanup retry": c.CleanupRetry, "send recovery": c.SendRecovery} {
		if err := validator.Validate(); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	if c.SendRecovery.RetryDelay <= c.Worker.OperationTimeout {
		return fmt.Errorf("send recovery retry delay must exceed worker operation timeout")
	}
	if c.DefaultPageSize < 1 || c.DefaultPageSize > 100 || c.CreationAttempts < 1 || c.FileAttempts < 1 || c.FileRetryDelay <= 0 || c.IntegrationTimeout <= 0 {
		return fmt.Errorf("valid pagination, retry and integration timeout settings are required")
	}
	if strings.ContainsAny(c.IdentityToken, " \t\r\n") || c.IdentityToken == "" {
		return fmt.Errorf("service identity and Identity directory token are required")
	}
	if c.Conversation.MaxParticipants > 100 {
		return fmt.Errorf("conversation participants exceed Identity directory batch capacity (100)")
	}
	if err := c.Conversation.Validate(); err != nil {
		return fmt.Errorf("conversation policy: %w", err)
	}
	if err := c.Messaging.Validate(); err != nil {
		return fmt.Errorf("messaging policy: %w", err)
	}
	for name, cfg := range map[string]grpcclient.Config{"identity": c.IdentityClient, "hiring": c.HiringClient, "file": c.FileClient} {
		if err := cfg.Validate(); err != nil {
			return fmt.Errorf("%s client: %w", name, err)
		}
	}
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
	id := ids["communication"]
	if id == uuid.Nil {
		return uuid.Nil, fmt.Errorf("communication service identity is required")
	}
	return id, nil
}
