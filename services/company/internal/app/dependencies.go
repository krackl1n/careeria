package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"google.golang.org/grpc"

	openfga "github.com/krackl1n/careeria/authz/openfga/grpc"
	"github.com/krackl1n/careeria/closer"
	grpcclient "github.com/krackl1n/careeria/grpc/client"
	"github.com/krackl1n/careeria/logger"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/company/internal/config"
	identityadapter "github.com/krackl1n/careeria/services/company/internal/integrations/identity"
	"github.com/krackl1n/careeria/tracing"
)

type Dependencies struct {
	Config                  config.Config
	Logger                  *slog.Logger
	Closer                  *closer.Closer
	Postgres                *postgres.Client
	Authorization           *openfga.Client
	AuthorizationConnection *grpc.ClientConn
	IdentityConnection      *grpc.ClientConn
}

func NewDependencies(ctx context.Context, cfg config.Config) (result *Dependencies, err error) {
	if ctx == nil {
		return nil, fmt.Errorf("company context is required")
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate company config: %w", err)
	}
	d := &Dependencies{Config: cfg, Logger: logger.New(cfg.Logger, nil), Closer: closer.New()}
	defer func() {
		if err != nil {
			err = errors.Join(err, d.Close())
		}
	}()
	telemetry, err := tracing.New(ctx, cfg.Tracing)
	if err != nil {
		return nil, fmt.Errorf("initialize tracing: %w", err)
	}
	d.Closer.AddFunc(func() error { return telemetry.Close(context.Background()) })
	d.Postgres, err = postgres.New(ctx, cfg.Postgres)
	if err != nil {
		return nil, fmt.Errorf("connect company postgres: %w", err)
	}
	d.Closer.Add(d.Postgres)
	d.IdentityConnection, err = identityadapter.NewConnection(cfg.IdentityClient, cfg.IntegrationTimeout, cfg.IdentityToken)
	if err != nil {
		return nil, fmt.Errorf("initialize company identity integration: %w", err)
	}
	d.Closer.Add(d.IdentityConnection)
	d.AuthorizationConnection, err = grpcclient.New(cfg.AuthorizationClient)
	if err != nil {
		return nil, fmt.Errorf("create OpenFGA connection: %w", err)
	}
	d.Closer.Add(d.AuthorizationConnection)
	d.Authorization, err = openfga.New(cfg.Authorization, d.AuthorizationConnection)
	if err != nil {
		return nil, fmt.Errorf("create OpenFGA client: %w", err)
	}

	if err := d.Authorization.Ping(ctx); err != nil {
		return nil, fmt.Errorf("connect OpenFGA: %w", err)
	}
	logger.SetDefault(d.Logger)
	return d, nil
}

func (d *Dependencies) Close() error {
	if d == nil || d.Closer == nil {
		return nil
	}

	return d.Closer.Close()
}
