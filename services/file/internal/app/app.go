package app

import (
	"fmt"

	pgx "github.com/jackc/pgx/v5"

	"github.com/krackl1n/careeria/clock"
	"github.com/krackl1n/careeria/grpc/interceptor"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	"github.com/krackl1n/careeria/idgen"
	"github.com/krackl1n/careeria/metrics"
	"github.com/krackl1n/careeria/services/file/internal/integrations/authorization"
	bindingrepo "github.com/krackl1n/careeria/services/file/internal/repository/binding"
	checkrepo "github.com/krackl1n/careeria/services/file/internal/repository/check"
	cleanuprepo "github.com/krackl1n/careeria/services/file/internal/repository/cleanup"
	filerepo "github.com/krackl1n/careeria/services/file/internal/repository/file"
	sessionrepo "github.com/krackl1n/careeria/services/file/internal/repository/uploadsession"
	bindinghandler "github.com/krackl1n/careeria/services/file/internal/transport/grpc/filebinding"
	uploadhandler "github.com/krackl1n/careeria/services/file/internal/transport/grpc/fileupload"
	"github.com/krackl1n/careeria/services/file/internal/transport/grpc/principal"
	bindingcase "github.com/krackl1n/careeria/services/file/internal/usecase/filebinding"
	checkcase "github.com/krackl1n/careeria/services/file/internal/usecase/filecheck"
	cleanupcase "github.com/krackl1n/careeria/services/file/internal/usecase/filecleanup"
	uploadcase "github.com/krackl1n/careeria/services/file/internal/usecase/fileupload"
	"github.com/krackl1n/careeria/txmanager"
)

type App struct {
	dependencies   *Dependencies
	clock          clock.System
	ids            idgen.UUID
	transactions   *txmanager.Manager[pgx.Tx]
	files          *filerepo.PostgresRepository
	sessions       *sessionrepo.PostgresRepository
	bindings       *bindingrepo.PostgresRepository
	checks         *checkrepo.PostgresRepository
	jobs           *cleanuprepo.PostgresRepository
	authorizer     *authorization.Authorizer
	callers        *principal.Resolver
	upload         *uploadcase.Service
	binding        *bindingcase.Service
	check          *checkcase.Service
	cleanup        *cleanupcase.Service
	uploadHandler  *uploadhandler.Handler
	bindingHandler *bindinghandler.Handler
	grpcServer     *grpcserver.Server
	metrics        *metrics.Component
	grpcMetrics    *interceptor.Metrics
}

func New(d *Dependencies) (*App, error) {
	if d == nil || d.Postgres == nil || d.Logger == nil || d.Closer == nil || d.Storage == nil || d.Scanner == nil {
		return nil, fmt.Errorf("file postgres, logger, closer, object storage and scanner are required")
	}
	if err := d.Config.Validate(); err != nil {
		return nil, err
	}
	identities, err := d.Config.ServicePrincipals()
	if err != nil {
		return nil, err
	}
	callers, err := principal.NewResolver(identities)
	if err != nil {
		return nil, err
	}
	authorizer, err := authorization.New(d.Config.AccessPolicy, identities)
	if err != nil {
		return nil, err
	}
	return &App{
		dependencies: d,
		clock:        clock.New(),
		ids:          idgen.NewUUID(),
		transactions: txmanager.New[pgx.Tx](d.Postgres),
		files:        filerepo.NewPostgresRepository(d.Postgres),
		sessions:     sessionrepo.NewPostgresRepository(d.Postgres),
		bindings:     bindingrepo.NewPostgresRepository(d.Postgres),
		checks:       checkrepo.NewPostgresRepository(d.Postgres),
		jobs:         cleanuprepo.NewPostgresRepository(d.Postgres),
		callers:      callers,
		authorizer:   authorizer,
	}, nil
}
