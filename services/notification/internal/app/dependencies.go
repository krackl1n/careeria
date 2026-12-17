package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"google.golang.org/grpc"

	"github.com/krackl1n/careeria/closer"
	grpcclient "github.com/krackl1n/careeria/grpc/client"
	"github.com/krackl1n/careeria/logger"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/notification/internal/config"
	identityclient "github.com/krackl1n/careeria/services/notification/internal/integrations/identity"
	"github.com/krackl1n/careeria/tracing"
)

type Dependencies struct {
	IdentityConnection *grpc.ClientConn
	Config             config.Config
	Logger             *slog.Logger
	Closer             *closer.Closer
	Postgres           *postgres.Client
}

func NewDependencies(ctx context.Context, cfg config.Config) (result *Dependencies, err error) {
	if ctx == nil {
		return nil, fmt.Errorf("notification context is required")
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate notification config: %w", err)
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
		return nil, fmt.Errorf("connect notification postgres: %w", err)
	}
	d.Closer.Add(d.Postgres)
	if cfg.Identity.Enabled {
		chain, err := identityclient.ClientInterceptors(cfg.Identity)
		if err != nil {
			return nil, err
		}
		d.IdentityConnection, err = grpcclient.New(cfg.IdentityClient, grpc.WithChainUnaryInterceptor(chain...))
		if err != nil {
			return nil, fmt.Errorf("connect identity recipient service: %w", err)
		}
		d.Closer.Add(d.IdentityConnection)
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
