package app

import (
	"context"
	"errors"
	"fmt"
	grpcinterceptor "github.com/krackl1n/careeria/grpc/client/interceptor"
	"log/slog"
	"time"

	openfga "github.com/krackl1n/careeria/authz/openfga/grpc"
	"github.com/krackl1n/careeria/closer"
	grpcclient "github.com/krackl1n/careeria/grpc/client"
	"github.com/krackl1n/careeria/logger"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/vacancy/internal/config"
	"google.golang.org/grpc"
)

type Dependencies struct {
	CompanyConnection *grpc.ClientConn

	Closer                  *closer.Closer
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
		Closer: closer.New(),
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

	d.Closer.Add(d.Postgres)

	companyConn, err := grpcclient.New(cfg.CompanyClient, grpc.WithChainUnaryInterceptor(grpcinterceptor.UnaryRequestID(), grpcinterceptor.UnaryValidation(), grpcinterceptor.UnaryMethodTimeout(grpcinterceptor.MethodTimeoutDeps{Provider: func(string) time.Duration { return cfg.IntegrationTimeout }})))
	if err != nil {
		return nil, fmt.Errorf("initialize company connection: %w", err)
	}
	d.Closer.Add(companyConn)
	d.CompanyConnection = companyConn

	d.AuthorizationConnection, err = grpcclient.New(cfg.AuthorizationClient)
	if err != nil {
		return nil, fmt.Errorf("initialize authorization connection: %w", err)
	}

	d.Closer.Add(d.AuthorizationConnection)

	d.Authorization, err = openfga.New(cfg.Authorization, d.AuthorizationConnection)
	if err != nil {
		return nil, fmt.Errorf("initialize authorization client: %w", err)
	}

	return d, nil
}

func (d *Dependencies) Close() error {
	if d == nil || d.Closer == nil {
		return nil
	}
	return d.Closer.Close()
}
