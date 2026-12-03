package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	openfga "github.com/krackl1n/careeria/authz/openfga/grpc"
	grpcclient "github.com/krackl1n/careeria/grpc/client"
	"github.com/krackl1n/careeria/logger"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/vacancy/internal/config"
	"google.golang.org/grpc"
)

type Dependencies struct {
	Config                  config.Config
	Logger                  *slog.Logger
	Postgres                *postgres.Client
	Authorization           *openfga.Client
	AuthorizationConnection *grpc.ClientConn
}

func NewDependencies(ctx context.Context, cfg config.Config) (result *Dependencies, err error) {
	if err = cfg.Validate(); err != nil {
		return nil, err
	}

	d := &Dependencies{
		Config: cfg,
		Logger: logger.New(cfg.Logger, nil),
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, d.Close())
		}
	}()
	d.Postgres, err = postgres.New(ctx, cfg.Postgres)
	if err != nil {
		return nil, fmt.Errorf("initialize postgres client: %w", err)
	}

	d.AuthorizationConnection, err = grpcclient.New(cfg.AuthorizationClient)
	if err != nil {
		return nil, fmt.Errorf("initialize authorization connection: %w", err)
	}

	d.Authorization, err = openfga.New(cfg.Authorization, d.AuthorizationConnection)
	if err != nil {
		return nil, fmt.Errorf("initialize authorization client: %w", err)
	}

	return d, nil
}

func (d *Dependencies) Close() error {
	if d == nil {
		return nil
	}

	var failures []error
	if d.AuthorizationConnection != nil {
		failures = append(failures, d.AuthorizationConnection.Close())
	}

	if d.Postgres != nil {
		failures = append(failures, d.Postgres.Close())
	}

	return errors.Join(failures...)
}
