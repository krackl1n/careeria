package app

import (
	"fmt"

	"github.com/jackc/pgx/v5"
	identitypb "github.com/krackl1n/careeria/contracts/gen/careeria/identity/admin/v1"

	"github.com/krackl1n/careeria/clock"
	"github.com/krackl1n/careeria/grpc/interceptor"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	"github.com/krackl1n/careeria/idgen"
	"github.com/krackl1n/careeria/metrics"
	"github.com/krackl1n/careeria/services/company/internal/integrations/identity"
	"github.com/krackl1n/careeria/services/company/internal/integrations/openfga"
	auditrepo "github.com/krackl1n/careeria/services/company/internal/repository/audit"
	companyrepo "github.com/krackl1n/careeria/services/company/internal/repository/company"
	companyviewrepo "github.com/krackl1n/careeria/services/company/internal/repository/companyview"
	creationrequestrepo "github.com/krackl1n/careeria/services/company/internal/repository/creationrequest"
	invitationrepo "github.com/krackl1n/careeria/services/company/internal/repository/invitation"
	memberrepo "github.com/krackl1n/careeria/services/company/internal/repository/member"
	outboxrepo "github.com/krackl1n/careeria/services/company/internal/repository/outbox"
	verificationrepo "github.com/krackl1n/careeria/services/company/internal/repository/verification"
	companyhandler "github.com/krackl1n/careeria/services/company/internal/transport/grpc/company"
	membershiphandler "github.com/krackl1n/careeria/services/company/internal/transport/grpc/membership"
	companycase "github.com/krackl1n/careeria/services/company/internal/usecase/company"
	expirycase "github.com/krackl1n/careeria/services/company/internal/usecase/invitationexpiry"
	membershipcase "github.com/krackl1n/careeria/services/company/internal/usecase/membership"
	"github.com/krackl1n/careeria/txmanager"
)

type App struct {
	dependencies      *Dependencies
	clock             clock.System
	ids               idgen.UUID
	transactions      *txmanager.Manager[pgx.Tx]
	authorizer        companycase.Authorizer
	identities        membershipcase.IdentityDirectory
	company           *companycase.Service
	membership        *membershipcase.Service
	expiry            *expirycase.Service
	companyHandler    *companyhandler.Handler
	membershipHandler *membershiphandler.Handler
	grpcServer        *grpcserver.Server
	metrics           *metrics.Component
	grpcMetrics       *interceptor.Metrics
	companies         *companyrepo.PostgresRepository
	members           *memberrepo.PostgresRepository
	invitations       *invitationrepo.PostgresRepository
	verifications     *verificationrepo.PostgresRepository
	receipts          *creationrequestrepo.PostgresRepository
	view              *companyviewrepo.PostgresRepository
	audit             *auditrepo.PostgresRepository
	outbox            *outboxrepo.PostgresRepository
}

type Option func(*App)

func WithAuthorizer(authorizer companycase.Authorizer) Option {
	return func(a *App) { a.authorizer = authorizer }
}

func WithIdentityDirectory(directory membershipcase.IdentityDirectory) Option {
	return func(a *App) { a.identities = directory }
}

func New(dependencies *Dependencies, options ...Option) (*App, error) {
	if dependencies == nil || dependencies.Postgres == nil || dependencies.Logger == nil || dependencies.Closer == nil {
		return nil, fmt.Errorf("company dependencies, postgres, logger and closer are required")
	}
	a := &App{dependencies: dependencies, clock: clock.New(), ids: idgen.NewUUID()}
	for _, option := range options {
		option(a)
	}

	if a.authorizer == nil {
		authorizer, err := openfga.NewAuthorizer(dependencies.Authorization, a.Members(), dependencies.Config.AccessPolicy)
		if err != nil {
			return nil, fmt.Errorf("initialize company authorization: %w", err)
		}
		a.authorizer = authorizer
	}

	if a.identities == nil {
		if dependencies.IdentityConnection == nil {
			return nil, fmt.Errorf("company identity directory connection is required")
		}
		directory, err := identity.NewDirectory(identitypb.NewIdentityDirectoryServiceClient(dependencies.IdentityConnection))
		if err != nil {
			return nil, fmt.Errorf("initialize company identity directory: %w", err)
		}
		a.identities = directory
	}

	return a, nil
}
