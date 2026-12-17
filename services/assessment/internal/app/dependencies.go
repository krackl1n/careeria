package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"google.golang.org/grpc"

	openfgaclient "github.com/krackl1n/careeria/authz/openfga/grpc"
	"github.com/krackl1n/careeria/closer"
	candidatepb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	retentionpb "github.com/krackl1n/careeria/contracts/gen/careeria/file/admin/v1"
	filepb "github.com/krackl1n/careeria/contracts/gen/careeria/file/v1"
	hiringpb "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	identitypb "github.com/krackl1n/careeria/contracts/gen/careeria/identity/admin/v1"
	runnerpb "github.com/krackl1n/careeria/contracts/gen/careeria/runner/admin/v1"
	vacancypb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	grpcclient "github.com/krackl1n/careeria/grpc/client"
	"github.com/krackl1n/careeria/logger"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/assessment/internal/config"
	"github.com/krackl1n/careeria/services/assessment/internal/integrations/candidate"
	"github.com/krackl1n/careeria/services/assessment/internal/integrations/file"
	"github.com/krackl1n/careeria/services/assessment/internal/integrations/hiring"
	"github.com/krackl1n/careeria/services/assessment/internal/integrations/identity"
	"github.com/krackl1n/careeria/services/assessment/internal/integrations/livekit"
	"github.com/krackl1n/careeria/services/assessment/internal/integrations/openfga"
	"github.com/krackl1n/careeria/services/assessment/internal/integrations/rpcclient"
	"github.com/krackl1n/careeria/services/assessment/internal/integrations/runner"
	"github.com/krackl1n/careeria/tracing"
)

type Dependencies struct {
	Config       config.Config
	Logger       *slog.Logger
	Closer       *closer.Closer
	Postgres     *postgres.Client
	Authorizer   openfga.Authorizer
	Identities   *identity.Directory
	Candidates   candidate.Directory
	Applications hiring.Applications
	LiveCoding   *livekit.Client
	Files        file.Client
	Runner       runner.Client
}

func NewDependencies(ctx context.Context, cfg config.Config) (_ *Dependencies, err error) {
	if ctx == nil {
		return nil, fmt.Errorf("assessment context is required")
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate assessment config: %w", err)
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
		return nil, fmt.Errorf("connect assessment postgres: %w", err)
	}
	d.Closer.Add(d.Postgres)

	authConn, err := d.connect("OpenFGA", cfg.AuthorizationClient)
	if err != nil {
		return nil, err
	}
	auth, err := openfgaclient.New(cfg.Authorization, authConn)
	if err != nil {
		return nil, fmt.Errorf("initialize OpenFGA: %w", err)
	}
	if err := auth.Ping(ctx); err != nil {
		return nil, fmt.Errorf("connect OpenFGA: %w", err)
	}
	d.Authorizer = openfga.Authorizer{Client: auth, TenantID: cfg.TenantID}

	identityAuth := rpcclient.Credentials("authorization", "Bearer "+cfg.IdentityToken)
	identityConn, err := d.connect("Identity", cfg.IdentityClient, rpcclient.Interceptors(cfg.IntegrationTimeout, identityAuth))
	if err != nil {
		return nil, err
	}
	d.Identities, err = identity.NewDirectory(identitypb.NewIdentityDirectoryServiceClient(identityConn))
	if err != nil {
		return nil, fmt.Errorf("initialize Identity directory: %w", err)
	}

	user := rpcclient.Interceptors(cfg.IntegrationTimeout, rpcclient.ForwardPrincipal)
	candidateConn, err := d.connect("Candidate", cfg.CandidateClient, user)
	if err != nil {
		return nil, err
	}
	d.Candidates = candidate.Directory{Client: candidatepb.NewCandidateQueryServiceClient(candidateConn)}

	hiringConn, err := d.connect("Hiring", cfg.HiringClient, user)
	if err != nil {
		return nil, err
	}
	vacancyConn, err := d.connect("Vacancy", cfg.VacancyClient, user)
	if err != nil {
		return nil, err
	}
	d.Applications = hiring.Applications{
		Hiring:    hiringpb.NewApplicationServiceClient(hiringConn),
		Vacancies: vacancypb.NewVacancyQueryServiceClient(vacancyConn),
	}
	d.LiveCoding = livekit.New(cfg.LiveKit)

	if cfg.RunnerEnabled() {
		if err := d.connectRunner(); err != nil {
			return nil, err
		}
	} else {
		d.Logger.Warn("sandbox runner is not configured, publication and runner workers are disabled")
	}
	logger.SetDefault(d.Logger)
	return d, nil
}

func (d *Dependencies) connectRunner() error {
	cfg := d.Config
	id, err := cfg.ServicePrincipal()
	if err != nil {
		return err
	}

	fileAuth := rpcclient.Credentials("x-principal-sub", id.String())
	fileConn, err := d.connect("File", cfg.FileClient, rpcclient.Interceptors(cfg.IntegrationTimeout, fileAuth))
	if err != nil {
		return err
	}
	d.Files = file.Client{
		Retention: retentionpb.NewFileRetentionServiceClient(fileConn),
		Bindings:  filepb.NewFileBindingServiceClient(fileConn),
	}

	runnerAuth := rpcclient.Credentials("authorization", "Bearer "+cfg.RunnerToken)
	runnerConn, err := d.connect("Runner", cfg.RunnerClient, rpcclient.Interceptors(cfg.IntegrationTimeout, runnerAuth))
	if err != nil {
		return err
	}
	d.Runner = runner.Client{Runner: runnerpb.NewSandboxRunnerServiceClient(runnerConn), Files: d.Files}
	return nil
}

func (d *Dependencies) connect(name string, cfg grpcclient.Config, opts ...grpc.DialOption) (*grpc.ClientConn, error) {
	conn, err := grpcclient.New(cfg, opts...)
	if err != nil {
		return nil, fmt.Errorf("initialize %s connection: %w", name, err)
	}
	d.Closer.Add(conn)
	return conn, nil
}

func (d *Dependencies) Close() error {
	return d.Closer.Close()
}
