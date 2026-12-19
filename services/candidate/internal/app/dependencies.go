package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	openfga "github.com/krackl1n/careeria/authz/openfga/grpc"
	"github.com/krackl1n/careeria/closer"
	grpcclient "github.com/krackl1n/careeria/grpc/client"
	clientinterceptor "github.com/krackl1n/careeria/grpc/client/interceptor"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/candidate/internal/config"
)

type Dependencies struct {
	Closer                  *closer.Closer
	Config                  config.Config
	Postgres                *postgres.Client
	Authorization           *openfga.Client
	AuthorizationConnection *grpc.ClientConn
	FileConnection          *grpc.ClientConn
	HiringConnection        *grpc.ClientConn
}

func NewDependencies(ctx context.Context, cfg config.Config) (result *Dependencies, err error) {
	if err = cfg.Validate(); err != nil {
		return nil, err
	}

	d := &Dependencies{
		Config: cfg,
		Closer: closer.New(),
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, d.Close())
		}
	}()
	d.Postgres, err = postgres.New(ctx, cfg.Postgres)
	if err != nil {
		return nil, fmt.Errorf("connect candidate postgres: %w", err)
	}

	d.Closer.Add(d.Postgres)

	d.AuthorizationConnection, err = grpcclient.New(cfg.AuthorizationClient)
	if err != nil {
		return nil, fmt.Errorf("create authorization connection: %w", err)
	}

	d.Closer.Add(d.AuthorizationConnection)

	d.Authorization, err = openfga.New(cfg.Authorization, d.AuthorizationConnection)
	if err != nil {
		return nil, err
	}

	if err = d.Authorization.Ping(ctx); err != nil {
		return nil, fmt.Errorf("connect OpenFGA: %w", err)
	}

	var principals map[string]uuid.UUID
	if err := json.Unmarshal([]byte(cfg.ServiceIdentities), &principals); err != nil {
		return nil, fmt.Errorf("decode candidate service identity: %w", err)
	}
	serviceID := principals["candidate"]
	if serviceID == uuid.Nil {
		return nil, fmt.Errorf("candidate service identity is required")
	}
	d.FileConnection, err = grpcclient.New(cfg.FileClient, grpc.WithChainUnaryInterceptor(
		clientinterceptor.UnaryRequestID(), clientinterceptor.UnaryValidation(),
		clientinterceptor.UnaryMethodTimeout(clientinterceptor.MethodTimeoutDeps{Provider: func(string) time.Duration { return cfg.FileTimeout }}),
		clientinterceptor.UnaryAuthentication(clientinterceptor.AuthenticationDeps{Provider: clientinterceptor.CredentialsProviderFunc(func(context.Context, string) (metadata.MD, error) {
			return metadata.Pairs("x-principal-sub", serviceID.String()), nil
		})}),
	))
	if err != nil {
		return nil, fmt.Errorf("create file connection: %w", err)
	}

	d.Closer.Add(d.FileConnection)
	d.HiringConnection, err = grpcclient.New(cfg.HiringClient, grpc.WithChainUnaryInterceptor(
		clientinterceptor.UnaryRequestID(), clientinterceptor.UnaryValidation(),
		clientinterceptor.UnaryMethodTimeout(clientinterceptor.MethodTimeoutDeps{Provider: func(string) time.Duration { return 5 * time.Second }}),
	))
	if err != nil {
		return nil, fmt.Errorf("create hiring connection: %w", err)
	}
	d.Closer.Add(d.HiringConnection)
	return d, nil
}

func (d *Dependencies) Close() error {
	if d == nil || d.Closer == nil {
		return nil
	}
	return d.Closer.Close()
}
