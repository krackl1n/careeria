package repository_test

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
	"github.com/krackl1n/careeria/services/assessment/db"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/assessmenttype"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	revisiondomain "github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/runnerjob"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/scoring"
	sessiondomain "github.com/krackl1n/careeria/services/assessment/internal/domain/session"
	submissiondomain "github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/task"
	templatedomain "github.com/krackl1n/careeria/services/assessment/internal/domain/template"
	"github.com/krackl1n/careeria/services/assessment/internal/repository/assessmentview"
	"github.com/krackl1n/careeria/services/assessment/internal/repository/creationrequest"
	"github.com/krackl1n/careeria/services/assessment/internal/repository/outbox"
	"github.com/krackl1n/careeria/services/assessment/internal/repository/review"
	"github.com/krackl1n/careeria/services/assessment/internal/repository/revision"
	jobrepo "github.com/krackl1n/careeria/services/assessment/internal/repository/runnerjob"
	"github.com/krackl1n/careeria/services/assessment/internal/repository/session"
	"github.com/krackl1n/careeria/services/assessment/internal/repository/submission"
	"github.com/krackl1n/careeria/services/assessment/internal/repository/template"
	"github.com/krackl1n/careeria/txmanager"
)

type database struct {
	client          *postgres.Client
	tx              *txmanager.Manager[pgx.Tx]
	templates       *template.PostgresRepository
	revisions       *revision.PostgresRepository
	sessions        *session.PostgresRepository
	submissions     *submission.PostgresRepository
	reviews         *review.PostgresRepository
	jobs            *jobrepo.PostgresRepository
	requests        *creationrequest.PostgresRepository
	outbox          *outbox.PostgresRepository
	views           *assessmentview.PostgresRepository
	now             time.Time
	migrationConfig migration.Config
	logger          *slog.Logger
}

func newDatabase(t *testing.T) *database {
	t.Helper()
	dsn := os.Getenv("ASSESSMENT_TEST_DSN")
	if dsn == "" {
		t.Skip("ASSESSMENT_TEST_DSN is not set")
	}
	ctx := t.Context()
	admin, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close(context.Background()) })
	name := "assessment_" + strings.ReplaceAll(uuid.NewString(), "-", "")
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
	cfg := migration.Config{DSN: parsed.String(), ServiceName: "assessment", Timeout: time.Minute, FS: db.Migrations()}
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
		Connection: postgres.ConnectionConfig{Host: parsed.Hostname(), Port: port, User: parsed.User.Username(), Password: password, Database: name, SSLMode: "disable"},
		MaxConns:   8, MinConns: 1, MaxConnLifetime: time.Hour, MaxConnIdleTime: time.Minute, HealthCheckPeriod: time.Minute,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return &database{
		client: client, tx: txmanager.New[pgx.Tx](client),
		templates: template.NewPostgresRepository(client), revisions: revision.NewPostgresRepository(client),
		sessions: session.NewPostgresRepository(client), submissions: submission.NewPostgresRepository(client),
		reviews: review.NewPostgresRepository(client), jobs: jobrepo.NewPostgresRepository(client),
		requests: creationrequest.NewPostgresRepository(client), outbox: outbox.NewPostgresRepository(client),
		views: assessmentview.NewPostgresRepository(client), now: time.Now().UTC().Truncate(time.Microsecond),
		migrationConfig: cfg, logger: logger,
	}
}

func requireError(t *testing.T, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Fatalf("error=%v want=%v", got, want)
	}
	var driver *pgconn.PgError
	if errors.As(got, &driver) {
		t.Fatalf("PostgreSQL error escaped: %v", got)
	}
}

func (d *database) storedTemplate(t *testing.T) *templatedomain.Template {
	t.Helper()
	entity, err := templatedomain.New(uuid.New(), uuid.New(), "Assessment", d.now)
	if err != nil {
		t.Fatal(err)
	}
	requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error { return d.templates.Create(ctx, entity, uuid.New(), "template-hash") }), nil)
	return entity
}

func registry(t *testing.T) *scoring.Registry {
	t.Helper()
	r, err := scoring.NewRegistry(scoring.StrictAutoV1{}, scoring.WeightedV1{}, scoring.LiveCodingRubricV1{})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func (d *database) published(t *testing.T, manual bool) *revisiondomain.Revision {
	t.Helper()
	parent := d.storedTemplate(t)
	policy, err := grading.NewStrictAuto("v1")
	if err != nil {
		t.Fatal(err)
	}
	kind := assessmenttype.PracticalCode
	if manual {
		kind = assessmenttype.LiveCoding
		policy, err = grading.NewLiveCodingRubric("v1", []grading.Criterion{{Key: "quality", Title: "Quality", Weight: 10000}})
		if err != nil {
			t.Fatal(err)
		}
	}
	config := revisiondomain.Configuration{AssessmentType: kind, ScoringPolicy: policy, TimeLimit: 10 * time.Minute, PassingThreshold: 7000, HasPassingThreshold: true}
	source, err := revisiondomain.New(uuid.New(), parent.ID, 1, config, d.now)
	if err != nil {
		t.Fatal(err)
	}
	requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error {
		if err := d.revisions.Create(ctx, source, uuid.New(), "revision-hash"); err != nil {
			return err
		}
		item, err := task.New(uuid.New(), source.ID, "Task", "Solve", uuid.New(), 9999999999, 0, []string{"go", "python"})
		if err != nil {
			return err
		}
		if err := source.ReplaceDraft(config, []task.Task{item}, d.now); err != nil {
			return err
		}
		if err := source.Publish(registry(t), []string{"go", "python"}, d.now); err != nil {
			return err
		}
		return d.revisions.Update(ctx, source, 1)
	}), nil)
	return source
}

func (d *database) started(t *testing.T, source *revisiondomain.Revision, reviewers []uuid.UUID) *sessiondomain.Session {
	t.Helper()
	current, err := sessiondomain.Assign(uuid.New(), source, uuid.New(), uuid.New(), reviewers, d.now.Add(time.Hour), d.now)
	if err != nil {
		t.Fatal(err)
	}
	requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error {
		if err := d.sessions.Create(ctx, current, uuid.New(), "session-hash"); err != nil {
			return err
		}
		if err := current.Start(source, d.now); err != nil {
			return err
		}
		return d.sessions.Update(ctx, current, 1)
	}), nil)
	return current
}

func (d *database) pending(t *testing.T, current *sessiondomain.Session, source *revisiondomain.Revision) *submissiondomain.Submission {
	t.Helper()
	attempt, err := submissiondomain.New(uuid.New(), uuid.New(), current, source, source.Tasks[0].ID(), "go", "package main\n", d.now)
	if err != nil {
		t.Fatal(err)
	}
	job, err := runnerjob.New(attempt, d.now)
	if err != nil {
		t.Fatal(err)
	}
	requireError(t, d.tx.Do(t.Context(), func(ctx context.Context) error {
		if err := d.submissions.Create(ctx, attempt, uuid.New(), "submission-hash"); err != nil {
			return err
		}
		if err := d.jobs.Create(ctx, job); err != nil {
			return err
		}
		before := current.Version
		if err := current.RecordSubmission(d.now); err != nil {
			return err
		}
		return d.sessions.Update(ctx, current, before)
	}), nil)
	return attempt
}
