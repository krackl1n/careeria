package app

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/krackl1n/careeria/clock"
	pb "github.com/krackl1n/careeria/contracts/gen/careeria/notification/v1"
	"github.com/krackl1n/careeria/grpc/interceptor"
	grpcserver "github.com/krackl1n/careeria/grpc/server"
	"github.com/krackl1n/careeria/idgen"
	"github.com/krackl1n/careeria/kafka"
	"github.com/krackl1n/careeria/metrics"
	"github.com/krackl1n/careeria/runtime"
	"github.com/krackl1n/careeria/services/notification/internal/integrations/authorization"
	"github.com/krackl1n/careeria/services/notification/internal/integrations/backoff"
	"github.com/krackl1n/careeria/services/notification/internal/integrations/email"
	"github.com/krackl1n/careeria/services/notification/internal/integrations/encoding"
	"github.com/krackl1n/careeria/services/notification/internal/integrations/eventinbox"
	"github.com/krackl1n/careeria/services/notification/internal/integrations/events"
	identityclient "github.com/krackl1n/careeria/services/notification/internal/integrations/identity"
	"github.com/krackl1n/careeria/services/notification/internal/integrations/render"
	"github.com/krackl1n/careeria/services/notification/internal/integrations/stream"
	attemptrepo "github.com/krackl1n/careeria/services/notification/internal/repository/attempt"
	inapprepo "github.com/krackl1n/careeria/services/notification/internal/repository/inapp"
	jobrepo "github.com/krackl1n/careeria/services/notification/internal/repository/job"
	processedrepo "github.com/krackl1n/careeria/services/notification/internal/repository/processed"
	quarantinerepo "github.com/krackl1n/careeria/services/notification/internal/repository/quarantine"
	revisionrepo "github.com/krackl1n/careeria/services/notification/internal/repository/revision"
	templaterepo "github.com/krackl1n/careeria/services/notification/internal/repository/template"
	transport "github.com/krackl1n/careeria/services/notification/internal/transport/grpc"
	handler "github.com/krackl1n/careeria/services/notification/internal/transport/grpc/notification"
	notificationcase "github.com/krackl1n/careeria/services/notification/internal/usecase/notification"
	"github.com/krackl1n/careeria/services/notification/internal/worker"
	"github.com/krackl1n/careeria/txmanager"
)

type App struct {
	dependencies *Dependencies
	service      *notificationcase.Service
	server       *grpcserver.Server
	metrics      *metrics.Component
	worker       *worker.Pool
	listener     *stream.Listener
	consumer     *kafka.Consumer
}

type requestTimeout time.Duration

func (t requestTimeout) Timeout(method string) time.Duration {
	if method == pb.NotificationService_ConnectStream_FullMethodName {
		return 0
	}
	return time.Duration(t)
}

func New(d *Dependencies) (*App, error) {
	if d == nil || d.Postgres == nil || d.Logger == nil || d.Closer == nil {
		return nil, fmt.Errorf("notification postgres, logger and closer are required")
	}
	cfg := d.Config
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	transactions := txmanager.New[pgx.Tx](d.Postgres)
	jobs := jobrepo.NewPostgresRepository(d.Postgres)
	templates := templaterepo.NewPostgresRepository(d.Postgres)
	revisions := revisionrepo.NewPostgresRepository(d.Postgres)
	attempts := attemptrepo.NewPostgresRepository(d.Postgres)
	inbox := inapprepo.NewPostgresRepository(d.Postgres)
	processed := processedrepo.NewPostgresRepository(d.Postgres)
	quarantine := quarantinerepo.NewPostgresRepository(d.Postgres)
	eventsInbox, err := eventinbox.New(transactions, processed)
	if err != nil {
		return nil, fmt.Errorf("create notification event inbox: %w", err)
	}
	authorizer, err := authorization.New(cfg.AccessPolicy)
	if err != nil {
		return nil, err
	}
	renderer, err := render.New(cfg.Render)
	if err != nil {
		return nil, err
	}
	hub, err := stream.NewHub(cfg.Stream)
	if err != nil {
		return nil, err
	}
	d.Closer.Add(hub)
	var recipients notificationcase.RecipientDirectory = identityclient.UnavailableDirectory{}
	if cfg.Identity.Enabled {
		if d.IdentityConnection == nil {
			return nil, fmt.Errorf("identity connection is required when recipient lookup is enabled")
		}
		client, err := identityclient.NewClient(d.IdentityConnection)
		if err != nil {
			return nil, err
		}
		recipients = client
	}
	var sender notificationcase.EmailSender
	var verification *email.Sender
	if cfg.SMTP.Enabled {
		verification, err = email.New(cfg.SMTP)
		sender = verification
		if err != nil {
			return nil, fmt.Errorf("initialize notification email: %w", err)
		}
	}
	service, err := notificationcase.NewService(
		jobs,
		templates,
		revisions,
		attempts,
		inbox,
		eventsInbox,
		quarantine,
		transactions,
		authorizer,
		renderer,
		hub,
		clock.New(),
		idgen.NewUUID(),
		encoding.Hasher{},
		backoff.New(cfg.RetryBase, cfg.RetryMax),
		recipients,
		sender,
		cfg.Delivery,
	)
	if err != nil {
		return nil, fmt.Errorf("create notification service: %w", err)
	}
	notifications, err := handler.NewHandler(service, cfg.ResyncInterval)
	if err != nil {
		return nil, err
	}
	metricsComponent, err := metrics.New(cfg.Metrics)
	if err != nil {
		return nil, fmt.Errorf("create notification metrics: %w", err)
	}
	grpcMetrics, err := interceptor.NewMetrics(interceptor.MetricsConfig{Namespace: metricsComponent.Namespace(), Subsystem: "grpc"}, metricsComponent.Registry())
	if err != nil {
		return nil, err
	}
	server, err := transport.NewServer(
		cfg.GRPCServer,
		d.Logger,
		grpcMetrics,
		notifications,
		&interceptor.MethodTimeoutConfig{Provider: requestTimeout(cfg.RequestTimeout)},
	)
	if err != nil {
		return nil, err
	}
	pool, err := worker.New(service, cfg.Worker, d.Logger)
	if err != nil {
		return nil, err
	}
	listener, err := stream.NewListener(d.Postgres.Pool(), hub)
	if err != nil {
		return nil, err
	}
	a := &App{dependencies: d, service: service, server: server, metrics: metricsComponent, worker: pool, listener: listener}
	if cfg.Events.Enabled {
		eventHandler, err := events.New(service, cfg.Events, cfg.SMTP.Enabled)
		if err != nil {
			return nil, err
		}
		if verification != nil {
			eventHandler.EnableVerification(verification, eventsInbox)
		}
		a.consumer, err = kafka.NewConsumer(cfg.Events.Consumer, eventHandler)
		if err != nil {
			return nil, fmt.Errorf("create notification event consumer: %w", err)
		}
		d.Closer.AddFunc(func() error { return a.consumer.Shutdown(context.Background()) })
	}
	return a, nil
}

func (a *App) Runtimes(ctx context.Context) ([]runtime.Component, error) {
	components := []runtime.Component{a.server}
	for _, runner := range []runtime.ContextRunner{a.listener, a.worker} {
		component, err := runtime.NewContextComponent(ctx, runner)
		if err != nil {
			return nil, err
		}
		components = append(components, component)
	}
	if a.metrics.Enabled() {
		components = append(components, a.metrics)
	}
	if a.consumer != nil {
		component, err := runtime.NewContextComponent(ctx, a.consumer)
		if err != nil {
			return nil, err
		}
		components = append(components, component)
	}
	return components, nil
}
