package app

import (
	"context"
	"errors"
	"fmt"

	openfga "github.com/krackl1n/careeria/authz/openfga/grpc"
	grpcclient "github.com/krackl1n/careeria/grpc/client"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/candidate/internal/config"
	"google.golang.org/grpc"
)

type Dependencies struct {
	Config                  config.Config
	Postgres                *postgres.Client
	Authorization           *openfga.Client
	AuthorizationConnection *grpc.ClientConn
	FileConnection          *grpc.ClientConn
}

func NewDependencies(ctx context.Context, cfg config.Config) (result *Dependencies, err error) {
	if err = cfg.Validate(); err != nil {
		return nil, err
	}

	d := &Dependencies{Config: cfg}
	defer func() {
		if err != nil {
			err = errors.Join(err, d.Close())
		}
	}()
	d.Postgres, err = postgres.New(ctx, cfg.Postgres)
	if err != nil {
		return nil, fmt.Errorf("connect candidate postgres: %w", err)
	}

	d.AuthorizationConnection, err = grpcclient.New(cfg.AuthorizationClient)
	if err != nil {
		return nil, fmt.Errorf("create authorization connection: %w", err)
	}

	d.Authorization, err = openfga.New(cfg.Authorization, d.AuthorizationConnection)
	if err != nil {
		return nil, err
	}

	if err = d.Authorization.Ping(ctx); err != nil {
		return nil, fmt.Errorf("connect OpenFGA: %w", err)
	}

	d.FileConnection, err = grpcclient.New(cfg.FileClient)
	if err != nil {
		return nil, fmt.Errorf("create file connection: %w", err)
	}

	return d, nil
}

func (d *Dependencies) Close() error {
	if d == nil {
		return nil
	}

	var errs []error
	if d.FileConnection != nil {
		errs = append(errs, d.FileConnection.Close())
	}

	if d.AuthorizationConnection != nil {
		errs = append(errs, d.AuthorizationConnection.Close())
	}

	if d.Postgres != nil {
		d.Postgres.Close()
	}

	return errors.Join(errs...)
}
