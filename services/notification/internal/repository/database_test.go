package repository_test

import (
	"context"
	"io"
	"log/slog"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/krackl1n/careeria/idgen"
	"github.com/krackl1n/careeria/migration"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/notification/db"
	"github.com/krackl1n/careeria/services/notification/internal/domain/policy"
	"github.com/krackl1n/careeria/services/notification/internal/integrations/authorization"
	"github.com/krackl1n/careeria/services/notification/internal/integrations/backoff"
	"github.com/krackl1n/careeria/services/notification/internal/integrations/encoding"
	"github.com/krackl1n/careeria/services/notification/internal/integrations/eventinbox"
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
	notificationcase "github.com/krackl1n/careeria/services/notification/internal/usecase/notification"
	"github.com/krackl1n/careeria/txmanager"
)

var ruRevision = uuid.MustParse("c0f6b9f1-0f38-47ee-aa39-ae64e91df002")
var enRevision = uuid.MustParse("c0f6b9f1-0f38-47ee-aa39-ae64e91df003")

type testClock struct{ nano atomic.Int64 }

func (c *testClock) Now() time.Time          { return time.Unix(0, c.nano.Load()).UTC() }
func (c *testClock) Advance(d time.Duration) { c.nano.Add(int64(d)) }

type fixture struct {
	directory notificationcase.RecipientDirectory
	email     notificationcase.EmailSender
	client    *postgres.Client
	tx        *txmanager.Manager[pgx.Tx]
	jobs      *jobrepo.PostgresRepository
	inbox     *inapprepo.PostgresRepository
	clock     *testClock
	actor     uuid.UUID
	recipient uuid.UUID
	service   *notificationcase.Service
	hub       *stream.Hub
	dsn       string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	dsn := os.Getenv("NOTIFICATION_TEST_DSN")
	if dsn == "" {
		t.Skip("NOTIFICATION_TEST_DSN is not set")
	}
	ctx := t.Context()
	admin, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close(context.Background()) })
	name := "notification_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = admin.Exec(context.Background(), "DROP DATABASE "+pgx.Identifier{name}.Sanitize()+" WITH (FORCE)")
	})
	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	parsed.Path = "/" + name
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	for range 2 {
		if err := migration.Run(
			ctx,
			logger,
			migration.Config{DSN: parsed.String(), ServiceName: "notification", Timeout: time.Minute, FS: db.Migrations()},
			migration.CommandUp,
		); err != nil {
			t.Fatal(err)
		}
	}
	port := 5432
	if parsed.Port() != "" {
		port, err = strconv.Atoi(parsed.Port())
		if err != nil {
			t.Fatal(err)
		}
	}
	password, _ := parsed.User.Password()
	client, err := postgres.New(
		ctx,
		postgres.Config{
			Connection:        postgres.ConnectionConfig{Host: parsed.Hostname(), Port: port, User: parsed.User.Username(), Password: password, Database: name, SSLMode: "disable"},
			MaxConns:          12,
			MinConns:          1,
			MaxConnLifetime:   time.Hour,
			MaxConnIdleTime:   time.Minute,
			HealthCheckPeriod: time.Minute,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	hub, err := stream.NewHub(stream.Config{Buffer: 16, MaxConnections: 100})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = hub.Close() })
	clock := &testClock{}
	clock.nano.Store(time.Now().UTC().Truncate(time.Microsecond).UnixNano())
	f := &fixture{
		directory: identityclient.UnavailableDirectory{},
		client:    client,
		tx:        txmanager.New[pgx.Tx](client),
		jobs:      jobrepo.NewPostgresRepository(client),
		inbox:     inapprepo.NewPostgresRepository(client),
		clock:     clock,
		actor:     uuid.New(),
		recipient: uuid.New(),
		hub:       hub,
		dsn:       parsed.String(),
	}
	f.service = f.build(t, f.jobs, f.inbox, nil)
	return f
}

func (f *fixture) build(t *testing.T, jobs notificationcase.JobRepository, inbox notificationcase.InboxRepository, renderer notificationcase.Renderer) *notificationcase.Service {
	t.Helper()
	auth, err := authorization.New(authorization.Config{Senders: []string{f.actor.String()}, AllowAnyRecipient: true})
	if err != nil {
		t.Fatal(err)
	}
	if renderer == nil {
		renderer, err = render.New(render.Config{MaxSubjectBytes: 4096, MaxBodyBytes: 65536})
		if err != nil {
			t.Fatal(err)
		}
	}
	events, err := eventinbox.New(f.tx, processedrepo.NewPostgresRepository(f.client))
	if err != nil {
		t.Fatal(err)
	}
	service, err := notificationcase.NewService(
		jobs,
		templaterepo.NewPostgresRepository(f.client),
		revisionrepo.NewPostgresRepository(f.client),
		attemptrepo.NewPostgresRepository(f.client),
		inbox,
		events,
		quarantinerepo.NewPostgresRepository(f.client),
		f.tx,
		auth,
		renderer,
		f.hub,
		f.clock,
		idgen.NewUUID(),
		encoding.Hasher{},
		backoff.New(time.Second, time.Minute),
		f.directory,
		f.email,
		policy.Delivery{Lease: 30 * time.Second, MaxAttempts: 3, MaxFanout: 20},
	)
	if err != nil {
		t.Fatal(err)
	}
	return service
}

func count(t *testing.T, f *fixture, table string) int {
	t.Helper()
	var n int
	if err := f.client.Executor(t.Context()).QueryRow(t.Context(), "SELECT count(*) FROM "+pgx.Identifier{"public", table}.Sanitize()).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
