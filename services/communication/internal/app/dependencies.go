package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	filepb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	hiringpb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	identitypb "github.com/krackl1n/careeria/contracts/gen/careeria/identity/admin/v1"
	fileadapter "github.com/krackl1n/careeria/services/communication/internal/integrations/file"
	hiringadapter "github.com/krackl1n/careeria/services/communication/internal/integrations/hiring"
	identityadapter "github.com/krackl1n/careeria/services/communication/internal/integrations/identity"
	authadapter "github.com/krackl1n/careeria/services/communication/internal/integrations/openfga"
	"github.com/krackl1n/careeria/services/communication/internal/integrations/rpcclient"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	openfga "github.com/krackl1n/careeria/authz/openfga/grpc"
	"github.com/krackl1n/careeria/closer"
	grpcclient "github.com/krackl1n/careeria/grpc/client"
	grpcinterceptor "github.com/krackl1n/careeria/grpc/client/interceptor"
	"github.com/krackl1n/careeria/logger"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/communication/internal/config"
	"github.com/krackl1n/careeria/tracing"
)

type Dependencies struct {
	Authorizer              *authadapter.Authorizer
	Identities              *identityadapter.Directory
	Contexts                *hiringadapter.ContextAuthority
	Files                   *fileadapter.Client
	Config                  config.Config
	Logger                  *slog.Logger
	Closer                  *closer.Closer
	Postgres                *postgres.Client
	Authorization           *openfga.Client
	AuthorizationConnection *grpc.ClientConn
}

func NewDependencies(ctx context.Context, cfg config.Config) (result *Dependencies, err error) {
	if ctx == nil {
		return nil, fmt.Errorf("communication context is required")
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate communication config: %w", err)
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
		return nil, fmt.Errorf("connect communication postgres: %w", err)
	}
	d.Closer.Add(d.Postgres)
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
	d.Authorizer, err = authadapter.NewAuthorizer(d.Authorization, cfg.AccessPolicy)
	if err != nil {
		return nil, fmt.Errorf("initialize communication authorization: %w", err)
	}
	identityConn, err := grpcclient.New(cfg.IdentityClient, grpc.WithChainUnaryInterceptor(rpcclient.Interceptors(cfg.IntegrationTimeout, metadata.Pairs("authorization", "Bearer "+cfg.IdentityToken))...))
	if err != nil {
		return nil, fmt.Errorf("initialize Identity connection: %w", err)
	}
	d.Closer.Add(identityConn)
	d.Identities, err = identityadapter.NewDirectory(identitypb.NewIdentityDirectoryServiceClient(identityConn))
	if err != nil {
		return nil, err
	}
	hiringConn, err := grpcclient.New(cfg.HiringClient, grpc.WithChainUnaryInterceptor(rpcclient.Interceptors(cfg.IntegrationTimeout, nil)...))
	if err != nil {
		return nil, fmt.Errorf("initialize Hiring connection: %w", err)
	}
	d.Closer.Add(hiringConn)
	d.Contexts, err = hiringadapter.NewContextAuthority(hiringpb.NewApplicationServiceClient(hiringConn), hiringpb.NewInterviewServiceClient(hiringConn))
	if err != nil {
		return nil, err
	}
	serviceID, err := cfg.ServicePrincipal()
	if err != nil {
		return nil, err
	}
	fileInterceptors := rpcclient.Interceptors(cfg.IntegrationTimeout, metadata.Pairs("x-principal-sub", serviceID.String()))
	fileInterceptors = append(fileInterceptors, grpcinterceptor.UnaryRetry(rpcclient.FileRetry(cfg.FileAttempts, cfg.FileRetryDelay)))
	fileConn, err := grpcclient.New(cfg.FileClient, grpc.WithChainUnaryInterceptor(fileInterceptors...))
	if err != nil {
		return nil, fmt.Errorf("initialize File connection: %w", err)
	}
	d.Closer.Add(fileConn)
	d.Files, err = fileadapter.NewClient(filepb.NewFileBindingServiceClient(fileConn), cfg.FileAttempts)
	if err != nil {
		return nil, err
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
