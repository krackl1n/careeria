package usecase_test

import (
	"context"
	"errors"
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
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/krackl1n/careeria/migration"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/file/db"
	"github.com/krackl1n/careeria/services/file/internal/repository/binding"
	"github.com/krackl1n/careeria/services/file/internal/repository/check"
	"github.com/krackl1n/careeria/services/file/internal/repository/cleanup"
	"github.com/krackl1n/careeria/services/file/internal/repository/file"
	"github.com/krackl1n/careeria/services/file/internal/repository/uploadsession"
	"github.com/krackl1n/careeria/txmanager"
)

type database struct {
	client   *postgres.Client
	tx       *txmanager.Manager[pgx.Tx]
	files    *file.PostgresRepository
	sessions *uploadsession.PostgresRepository
	bindings *binding.PostgresRepository
	checks   *check.PostgresRepository
	jobs     *cleanup.PostgresRepository
	now      time.Time
	dsn      string
}

func newDatabase(t *testing.T) *database {
	t.Helper()
	dsn := os.Getenv("FILE_TEST_DSN")
	if dsn == "" {
		t.Skip("FILE_TEST_DSN is not set")
	}
	ctx := t.Context()
	admin, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close(context.Background()) })
	name := "file_" + strings.ReplaceAll(uuid.NewString(), "-", "")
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
	cfg := migration.Config{DSN: parsed.String(), ServiceName: "file", Timeout: time.Minute, FS: db.Migrations()}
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
		client: client, tx: txmanager.New[pgx.Tx](client),
		files: file.NewPostgresRepository(client), sessions: uploadsession.NewPostgresRepository(client),
		bindings: binding.NewPostgresRepository(client), checks: check.NewPostgresRepository(client),
		jobs: cleanup.NewPostgresRepository(client), now: time.Now().UTC().Truncate(time.Microsecond), dsn: parsed.String(),
	}
}

func requireError(t *testing.T, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Fatalf("error = %v, want %v", got, want)
	}
	var driver *pgconn.PgError
	if errors.As(got, &driver) {
		t.Fatalf("driver error escaped: %v", got)
	}
}
