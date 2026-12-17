package repository_test

import (
	"context"
	"io"
	"log/slog"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	"github.com/krackl1n/careeria/migration"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/company/db"
	companydomain "github.com/krackl1n/careeria/services/company/internal/domain/company"
	memberdomain "github.com/krackl1n/careeria/services/company/internal/domain/member"
	"github.com/krackl1n/careeria/services/company/internal/domain/registration"
	"github.com/krackl1n/careeria/services/company/internal/domain/role"
	"github.com/krackl1n/careeria/services/company/internal/repository/audit"
	"github.com/krackl1n/careeria/services/company/internal/repository/company"
	"github.com/krackl1n/careeria/services/company/internal/repository/companyview"
	"github.com/krackl1n/careeria/services/company/internal/repository/creationrequest"
	"github.com/krackl1n/careeria/services/company/internal/repository/invitation"
	"github.com/krackl1n/careeria/services/company/internal/repository/member"
	"github.com/krackl1n/careeria/services/company/internal/repository/outbox"
	"github.com/krackl1n/careeria/services/company/internal/repository/verification"
	"github.com/krackl1n/careeria/txmanager"
)

type database struct {
	client        *postgres.Client
	tx            *txmanager.Manager[pgx.Tx]
	companies     *company.PostgresRepository
	members       *member.PostgresRepository
	invitations   *invitation.PostgresRepository
	verifications *verification.PostgresRepository
	receipts      *creationrequest.PostgresRepository
	view          *companyview.PostgresRepository
	audit         *audit.PostgresRepository
	outbox        *outbox.PostgresRepository
	now           time.Time
	actor         uuid.UUID
	dsn           string
}

func newDatabase(t *testing.T) *database {
	t.Helper()
	dsn := os.Getenv("COMPANY_TEST_DSN")
	if dsn == "" {
		t.Skip("COMPANY_TEST_DSN is not set")
	}
	ctx := t.Context()
	admin, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close(context.Background()) })
	name := "company_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err = admin.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize()); err != nil {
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
	cfg := migration.Config{DSN: parsed.String(), ServiceName: "company", Timeout: time.Minute, FS: db.Migrations()}
	for range 2 {
		if err := migration.Run(ctx, logger, cfg, migration.CommandUp); err != nil {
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
	client, err := postgres.New(ctx, postgres.Config{
		Connection: postgres.ConnectionConfig{
			Host:     parsed.Hostname(),
			Port:     port,
			User:     parsed.User.Username(),
			Password: password,
			Database: name,
			SSLMode:  "disable",
		},
		MaxConns: 8, MinConns: 1, MaxConnLifetime: time.Hour, MaxConnIdleTime: time.Minute, HealthCheckPeriod: time.Minute,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return &database{
		client: client, tx: txmanager.New[pgx.Tx](client), companies: company.NewPostgresRepository(client),
		members: member.NewPostgresRepository(client), invitations: invitation.NewPostgresRepository(client),
		verifications: verification.NewPostgresRepository(client), receipts: creationrequest.NewPostgresRepository(client),
		view: companyview.NewPostgresRepository(client), audit: audit.NewPostgresRepository(client), outbox: outbox.NewPostgresRepository(client),
		now: time.Now().UTC().Truncate(time.Microsecond), actor: uuid.New(), dsn: parsed.String(),
	}
}

func (d *database) company(t *testing.T) *companydomain.Company {
	t.Helper()
	c, err := companydomain.New(
		uuid.New(),
		companydomain.Profile{
			Name:         "Acme",
			Registration: registration.Details{LegalName: "Acme LLC", Country: "US", Number: "123"},
		},
		d.now,
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := d.companies.Create(t.Context(), c, uuid.New(), "company-hash"); err != nil {
		t.Fatal(err)
	}

	return c
}

func (d *database) member(t *testing.T, c *companydomain.Company, r role.Role) *memberdomain.Member {
	t.Helper()
	m, err := memberdomain.New(uuid.New(), c.ID, uuid.New(), r, d.now)
	if err != nil {
		t.Fatal(err)
	}

	if err := d.members.Create(t.Context(), m); err != nil {
		t.Fatal(err)
	}

	return m
}
