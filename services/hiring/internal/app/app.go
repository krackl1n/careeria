package app

import (
	"context"
	"errors"
	"fmt"
	candidatepb "github.com/krackl1n/careeria/contracts/gen/careeria/candidate/v1"
	companypb "github.com/krackl1n/careeria/contracts/gen/careeria/company/v1"
	vacancypb "github.com/krackl1n/careeria/contracts/gen/careeria/vacancy/v1"
	"github.com/krackl1n/careeria/services/hiring/internal/integrations/eligibility"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc"

	sharedclock "github.com/krackl1n/careeria/clock"
	hiringv1 "github.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1"
	"github.com/krackl1n/careeria/grpc/authentication"
	grpcinterceptor "github.com/krackl1n/careeria/grpc/interceptor"
	"github.com/krackl1n/careeria/grpc/matcher"
	grpcpreset "github.com/krackl1n/careeria/grpc/preset"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	sharedidgen "github.com/krackl1n/careeria/idgen"
	sharedmetrics "github.com/krackl1n/careeria/metrics"
	sharedruntime "github.com/krackl1n/careeria/runtime"
	authadapter "github.com/krackl1n/careeria/services/hiring/internal/integrations/openfga"
	applicationrepo "github.com/krackl1n/careeria/services/hiring/internal/repository/application"
	interviewrepo "github.com/krackl1n/careeria/services/hiring/internal/repository/interview"
	offerrepo "github.com/krackl1n/careeria/services/hiring/internal/repository/offer"
	outboxrepo "github.com/krackl1n/careeria/services/hiring/internal/repository/outbox"
	hiringgrpc "github.com/krackl1n/careeria/services/hiring/internal/transport/grpc"
	applicationhandler "github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/application"
	interviewhandler "github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/interview"
	offerhandler "github.com/krackl1n/careeria/services/hiring/internal/transport/grpc/offer"
	applicationcase "github.com/krackl1n/careeria/services/hiring/internal/usecase/application"
	interviewcase "github.com/krackl1n/careeria/services/hiring/internal/usecase/interview"
	offercase "github.com/krackl1n/careeria/services/hiring/internal/usecase/offer"
	"github.com/krackl1n/careeria/txmanager"
)

type App struct {
	applicationAuthorizer applicationcase.Authorizer
	interviewAuthorizer   interviewcase.Authorizer
	offerAuthorizer       offercase.Authorizer
	meetingRooms          interviewcase.MeetingRooms
	applicationService    *applicationcase.Service
	interviewService      *interviewcase.Service
	offerService          *offercase.Service
	applicationHandler    *applicationhandler.Handler
	interviewHandler      *interviewhandler.Handler
	offerHandler          *offerhandler.Handler
	applications          *applicationrepo.PostgresRepository
	interviews            *interviewrepo.PostgresRepository
	offers                *offerrepo.PostgresRepository
	outbox                *outboxrepo.PostgresRepository
	transactions          *txmanager.Manager[pgx.Tx]
	dependencies          *Dependencies
	clock                 sharedclock.Clock
	idGenerator           *sharedidgen.UUID
	metrics               *sharedmetrics.Component
	grpcMetrics           *grpcinterceptor.Metrics
	grpcServer            *grpcserver.Server
}

func New(dependencies *Dependencies, options ...Option) (*App, error) {
	if dependencies == nil {
		return nil, errors.New("application dependencies are required")
	}
	if dependencies.Logger == nil {
		return nil, errors.New("application logger is required")
	}
	if dependencies.Closer == nil {
		return nil, errors.New("application closer is required")
	}

	idGen := sharedidgen.NewUUID()
	application := &App{
		dependencies: dependencies,
		clock:        sharedclock.New(),
		idGenerator:  &idGen,
	}
	for _, option := range options {
		option(application)
	}
	if dependencies.Authorization != nil {
		authorizer, err := authadapter.New(dependencies.Authorization, dependencies.Config.AuthorizationTenant)
		if err != nil {
			return nil, err
		}
		if os.Getenv("HIRING_CONTEXTUAL_RELATIONSHIPS") == "true" {
			if dependencies.CandidateConnection == nil || dependencies.VacancyConnection == nil {
				return nil, errors.New("hiring relationships need Candidate and Vacancy")
			}
			authorizer = authorizer.WithRelationships(eligibility.Relationships{Memberships: companypb.NewMembershipServiceClient(dependencies.CompanyConnection),
				Client:       eligibility.New(candidatepb.NewCandidateQueryServiceClient(dependencies.CandidateConnection), vacancypb.NewVacancyQueryServiceClient(dependencies.VacancyConnection)),
				Applications: application.Applications(), Interviews: application.Interviews(),
			})
		}
		if application.applicationAuthorizer == nil {
			application.applicationAuthorizer = authorizer
		}
		if application.interviewAuthorizer == nil {
			application.interviewAuthorizer = authorizer
		}
		if application.offerAuthorizer == nil {
			application.offerAuthorizer = authorizer
		}
	}
	return application, nil
}

func (a *App) Runtimes(ctx context.Context) ([]sharedruntime.Component, error) {
	metrics, err := a.Metrics()
	if err != nil {
		return nil, fmt.Errorf("initialize metrics: %w", err)
	}

	server, err := a.GRPCServer()
	if err != nil {
		return nil, fmt.Errorf("initialize gRPC server: %w", err)
	}

	components := []sharedruntime.Component{server}
	if a.dependencies.Config.Metrics.Enabled {
		components = append(components, metrics)
	}

	offers, err := a.OfferService()
	if err != nil {
		return nil, err
	}
	components = append(components, sharedruntime.NewPeriodic(ctx, "offer-expiration", 5*time.Second, a.dependencies.Logger, func(ctx context.Context) error {
		due, err := a.Offers().ListDue(ctx, a.clock.Now().UTC(), 50)
		if err != nil {
			return err
		}
		var failures []error
		for _, item := range due {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err := offers.ExpireOffer(ctx, item.ID, item.Version); err != nil {
				failures = append(failures, err)
			}
		}
		return errors.Join(failures...)
	}))
	return components, nil
}

func (a *App) Metrics() (*sharedmetrics.Component, error) {
	if a == nil || a.dependencies == nil {
		return nil, errors.New("application is not initialized")
	}
	if a.metrics != nil {
		return a.metrics, nil
	}

	metrics, err := sharedmetrics.New(a.dependencies.Config.Metrics)
	if err != nil {
		return nil, err
	}

	a.metrics = metrics
	return a.metrics, nil
}

func (a *App) GRPCMetrics() (*grpcinterceptor.Metrics, error) {
	if a.grpcMetrics != nil {
		return a.grpcMetrics, nil
	}

	metrics, err := a.Metrics()
	if err != nil {
		return nil, err
	}

	result, err := grpcinterceptor.NewMetrics(
		grpcinterceptor.MetricsConfig{
			Namespace: a.dependencies.Config.Metrics.Namespace,
			Subsystem: "hiring",
		},
		metrics.Registry(),
	)
	if err != nil {
		return nil, fmt.Errorf("initialize gRPC metrics: %w", err)
	}

	a.grpcMetrics = result
	return result, nil
}

func (a *App) GRPCServer() (*grpcserver.Server, error) {
	if a.grpcServer != nil {
		return a.grpcServer, nil
	}

	metrics, err := a.GRPCMetrics()
	if err != nil {
		return nil, err
	}

	applications, err := a.ApplicationHandler()
	if err != nil {
		return nil, err
	}
	interviews, err := a.InterviewHandler()
	if err != nil {
		return nil, err
	}
	offers, err := a.OfferHandler()
	if err != nil {
		return nil, err
	}

	preset := grpcpreset.Server(grpcpreset.ServerConfig{
		Logger:        a.dependencies.Logger,
		Metrics:       metrics,
		ErrorResolver: hiringgrpc.NewErrorResolver(),
		Authentication: &grpcinterceptor.AuthenticationConfig{
			Authenticator: authentication.ForwardedPrincipal{},
			Matcher: matcher.MatchServices(
				hiringv1.ApplicationService_ServiceDesc.ServiceName,
				hiringv1.InterviewService_ServiceDesc.ServiceName,
				hiringv1.OfferService_ServiceDesc.ServiceName,
			),
		},
	})

	server, err := grpcserver.New(
		a.dependencies.Config.GRPCServer,
		grpcserver.WithUnaryInterceptors(preset.Unary...),
		grpcserver.WithStreamInterceptors(preset.Stream...),
		grpcserver.WithServerOptions(grpc.StatsHandler(preset.StatsHandler)),
	)
	if err != nil {
		return nil, err
	}

	hiringv1.RegisterApplicationServiceServer(server.GRPC(), applications)
	hiringv1.RegisterInterviewServiceServer(server.GRPC(), interviews)
	hiringv1.RegisterOfferServiceServer(server.GRPC(), offers)
	a.grpcServer = server
	return a.grpcServer, nil
}
