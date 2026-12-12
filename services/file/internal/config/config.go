package config

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	grpcserver "github.com/krackl1n/careeria/grpc/server"
	"github.com/krackl1n/careeria/logger"
	"github.com/krackl1n/careeria/metrics"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/file/internal/domain/policy"
	"github.com/krackl1n/careeria/services/file/internal/integrations/authorization"
	"github.com/krackl1n/careeria/services/file/internal/integrations/clamav"
	"github.com/krackl1n/careeria/services/file/internal/integrations/minio"
	"github.com/krackl1n/careeria/services/file/internal/usecase/filebinding"
	"github.com/krackl1n/careeria/services/file/internal/usecase/filecheck"
	"github.com/krackl1n/careeria/services/file/internal/usecase/filecleanup"
	"github.com/krackl1n/careeria/services/file/internal/usecase/fileupload"
	"github.com/krackl1n/careeria/services/file/internal/worker"
	"github.com/krackl1n/careeria/shutdown"
	"github.com/krackl1n/careeria/tracing"
)

type Config struct {
	GRPCServer        grpcserver.Config
	RequestTimeout    time.Duration
	Metrics           metrics.Config
	Tracing           tracing.Config
	Shutdown          shutdown.Config
	Storage           minio.Config
	Antivirus         clamav.Config
	AccessPolicy      authorization.Policy
	ServiceIdentities string
	Worker            worker.Config
	RetryBase         time.Duration
	RetryMax          time.Duration
	Retention         policy.Retention
	Upload            fileupload.Config
	Binding           filebinding.Config
	Check             filecheck.Config
	Cleanup           filecleanup.Config
	Purposes          policy.Catalog
	MigrationTimeout  time.Duration
	Logger            logger.Config
	Postgres          postgres.Config
}

func (c Config) Validate() error {
	if c.MigrationTimeout <= 0 {
		return fmt.Errorf("file migration timeout must be positive")
	}
	if err := c.Logger.Validate(); err != nil {
		return fmt.Errorf("validate file logger config: %w", err)
	}
	if err := c.Postgres.Validate(); err != nil {
		return fmt.Errorf("validate file postgres config: %w", err)
	}
	if c.RequestTimeout <= 0 || c.RetryBase <= 0 || c.RetryMax < c.RetryBase {
		return fmt.Errorf("file request timeout and retry bounds must be positive")
	}
	if _, err := c.ServicePrincipals(); err != nil {
		return err
	}

	if len(c.Purposes) == 0 {
		return fmt.Errorf("file purpose policies are required")
	}
	for purpose, p := range c.Purposes {
		if p.MaxSizeBytes > c.Storage.MaxInspectBytes || p.MaxSizeBytes > c.Antivirus.MaxStreamBytes {
			return fmt.Errorf("purpose %q exceeds inspection or antivirus stream limit", purpose)
		}
	}
	if c.Storage.SettleDelay >= c.Storage.Timeout || c.Storage.Timeout > c.Cleanup.OperationTimeout || c.Check.InspectionTimeout < c.Antivirus.Timeout || c.Retention.WriteGrace < c.Storage.Timeout || c.Retention.WriteGrace < c.Cleanup.OperationTimeout {
		return fmt.Errorf("file operation timeouts, inspection budget and write grace are inconsistent")
	}
	for _, item := range []struct {
		name  string
		value interface{ Validate() error }
	}{
		{"grpc", c.GRPCServer},
		{"metrics", c.Metrics},
		{"tracing", c.Tracing},
		{"shutdown", c.Shutdown},
		{"storage", c.Storage},
		{"antivirus", c.Antivirus},
		{"worker", c.Worker},
		{"access policy", c.AccessPolicy},
		{"upload", c.Upload},
		{"binding", c.Binding},
		{"check", c.Check},
		{"cleanup", c.Cleanup},
		{"purposes", c.Purposes},
		{"retention", c.Retention},
	} {
		if err := item.value.Validate(); err != nil {
			return fmt.Errorf("validate file %s configuration: %w", item.name, err)
		}
	}
	return nil
}

func (c Config) ServicePrincipals() (map[string]uuid.UUID, error) {
	var raw map[string]string
	if err := json.Unmarshal([]byte(c.ServiceIdentities), &raw); err != nil || len(raw) == 0 {
		return nil, fmt.Errorf("FILE_SERVICE_IDENTITIES must be a JSON object of service names and principal UUIDs")
	}
	result := make(map[string]uuid.UUID, len(raw))
	seen := map[uuid.UUID]bool{}
	for service, value := range raw {
		id, err := uuid.Parse(value)
		if err != nil || id == uuid.Nil || seen[id] || service == "" {
			return nil, fmt.Errorf("invalid or duplicate file service identity")
		}
		seen[id] = true
		if _, ok := c.AccessPolicy.Services[service]; !ok {
			return nil, fmt.Errorf("file service %q has no resource access policy", service)
		}
		result[service] = id
	}
	return result, nil
}
