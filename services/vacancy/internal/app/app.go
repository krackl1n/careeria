package app

import (
	"errors"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/clock"
	companypb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	"github.com/krackl1n/careeria/idgen"
	companyadapter "github.com/krackl1n/careeria/services/vacancy/internal/integrations/company"
	vacancyopenfga "github.com/krackl1n/careeria/services/vacancy/internal/integrations/openfga"
	creationrepo "github.com/krackl1n/careeria/services/vacancy/internal/repository/creationrequest"
	outboxrepo "github.com/krackl1n/careeria/services/vacancy/internal/repository/outbox"
	vacancyrepo "github.com/krackl1n/careeria/services/vacancy/internal/repository/vacancy"
	vacancyhandler "github.com/krackl1n/careeria/services/vacancy/internal/transport/grpc/vacancy"
	commands "github.com/krackl1n/careeria/services/vacancy/internal/usecase/vacancy"
	queries "github.com/krackl1n/careeria/services/vacancy/internal/usecase/vacancyquery"
	"github.com/krackl1n/careeria/txmanager"
)

type App struct {
	companies     commands.CompanyDirectory
	requests      *creationrepo.PostgresRepository
	dependencies  *Dependencies
	vacancies     *vacancyrepo.PostgresRepository
	outbox        *outboxrepo.PostgresRepository
	transactions  *txmanager.Manager[pgx.Tx]
	clock         clock.System
	ids           idgen.UUID
	vacancy       *commands.Service
	vacancyQuery  *queries.Service
	authorization vacancyhandler.Authorizer
	handler       *vacancyhandler.Handler
	queryHandler  *vacancyhandler.QueryHandler
	authorized    *vacancyhandler.AuthorizedService
	grpcServer    *grpcserver.Server
}

type Option func(*App)

func WithCompanyDirectory(directory commands.CompanyDirectory) Option {
	return func(a *App) { a.companies = directory }
}

func WithAuthorization(authorization vacancyhandler.Authorizer) Option {
	return func(a *App) { a.authorization = authorization }
}

func New(dependencies *Dependencies, options ...Option) (*App, error) {
	if dependencies == nil {
		return nil, errors.New("vacancy dependencies are required")
	}

	if dependencies.Postgres == nil {
		return nil, errors.New("vacancy postgres client is required")
	}

	if dependencies.Logger == nil {
		return nil, errors.New("vacancy logger is required")
	}

	a := &App{
		dependencies: dependencies,
		clock:        clock.New(),
		ids:          idgen.NewUUID(),
	}
	for _, option := range options {
		option(a)
	}

	if a.authorization == nil {
		if dependencies.Authorization == nil {
			return nil, errors.New("vacancy authorization client is required")
		}

		authorizer, err := vacancyopenfga.NewAuthorizer(dependencies.Authorization)
		if err != nil {
			return nil, fmt.Errorf("initialize authorization adapter: %w", err)
		}

		if os.Getenv("VACANCY_CONTEXTUAL_MEMBERSHIP") == "true" {
			if dependencies.CompanyConnection == nil {
				return nil, errors.New("vacancy company connection is required")
			}
			authorizer = authorizer.WithMembership(companyadapter.Membership{
				Directory: companyadapter.New(companypb.NewCompanyServiceClient(dependencies.CompanyConnection)),
				Client:    companypb.NewMembershipServiceClient(dependencies.CompanyConnection),
			})
		}
		a.authorization = authorizer
	}

	if a.companies == nil {
		if dependencies.CompanyConnection == nil {
			return nil, errors.New("vacancy company connection is required")
		}
		a.companies = companyadapter.New(companypb.NewCompanyServiceClient(dependencies.CompanyConnection))
	}
	return a, nil
}
