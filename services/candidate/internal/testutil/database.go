package testutil

import (
	"context"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/migration"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/candidate/db"
)

// Database uses a disposable PostgreSQL instance; its test role needs CREATEDB.
// Each test gets an independent database, including queues and migration metadata.
func Database(t *testing.T) *postgres.Client {
	t.Helper()
	host := os.Getenv("CANDIDATE_TEST_POSTGRES_HOST")
	if host == "" {
		t.Skip("CANDIDATE_TEST_POSTGRES_HOST is not set")
	}
	port, err := strconv.Atoi(os.Getenv("CANDIDATE_TEST_POSTGRES_PORT"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := postgres.DefaultConfig()
	cfg.Connection = postgres.ConnectionConfig{Host: host, Port: port, Database: "candidate", User: "candidate", Password: "candidate", SSLMode: "disable"}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	admin, err := postgres.New(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close() })
	name := "candidate_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	quoted := pgx.Identifier{name}.Sanitize()
	if _, err := admin.Executor(ctx).Exec(ctx, "CREATE DATABASE "+quoted); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := admin.Executor(ctx).Exec(ctx, "DROP DATABASE "+quoted+" WITH (FORCE)"); err != nil {
			t.Error(err)
		}
	})
	cfg.Connection.Database = name
	client, err := postgres.New(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	if err := migration.Run(ctx, slog.Default(), migration.Config{DSN: cfg.DSN(), ServiceName: "candidate", Timeout: time.Minute, FS: db.Migrations()}, migration.CommandUp); err != nil {
		t.Fatal(err)
	}
	return client
}
