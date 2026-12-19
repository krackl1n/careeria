package repository_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/krackl1n/careeria/migration"
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/hiring/db"
	a "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	e "github.com/krackl1n/careeria/services/hiring/internal/domain/event"
	i "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
	o "github.com/krackl1n/careeria/services/hiring/internal/domain/offer"
	"github.com/krackl1n/careeria/services/hiring/internal/domain/policy"
	"github.com/krackl1n/careeria/services/hiring/internal/integrations/events"
	"github.com/krackl1n/careeria/services/hiring/internal/repository"
	ar "github.com/krackl1n/careeria/services/hiring/internal/repository/application"
	ir "github.com/krackl1n/careeria/services/hiring/internal/repository/interview"
	or "github.com/krackl1n/careeria/services/hiring/internal/repository/offer"
	er "github.com/krackl1n/careeria/services/hiring/internal/repository/outbox"
	"github.com/krackl1n/careeria/services/hiring/internal/testutil"
	"github.com/krackl1n/careeria/services/hiring/internal/usecase/apperr"
	applicationuc "github.com/krackl1n/careeria/services/hiring/internal/usecase/application"
	offeruc "github.com/krackl1n/careeria/services/hiring/internal/usecase/offer"
	"github.com/krackl1n/careeria/txmanager"
)

type database struct {
	client       *postgres.Client
	tx           *txmanager.Manager[pgx.Tx]
	applications *ar.PostgresRepository
	interviews   *ir.PostgresRepository
	offers       *or.PostgresRepository
	outbox       *er.PostgresRepository
	now          time.Time
	actor        uuid.UUID
}

func newDatabase(t *testing.T) *database {
	t.Helper()
	dsn := os.Getenv("HIRING_TEST_DSN")
	if dsn == "" {
		t.Skip("HIRING_TEST_DSN is not set")
	}
	ctx := t.Context()
	admin, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close(context.Background()) })
	name := "hiring_" + strings.ReplaceAll(uuid.NewString(), "-", "")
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
	if err := migration.Run(
		ctx,
		logger,
		migration.Config{DSN: parsed.String(), ServiceName: "hiring", Timeout: time.Minute, FS: db.Migrations()},
		migration.CommandUp,
	); err != nil {
		t.Fatal(err)
	}
	if err := migration.Run(
		ctx,
		logger,
		migration.Config{DSN: parsed.String(), ServiceName: "hiring", Timeout: time.Minute, FS: db.Migrations()},
		migration.CommandUp,
	); err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(parsed.Port())
	if err != nil {
		t.Fatal(err)
	}
	password, _ := parsed.User.Password()
	client, err := postgres.New(
		ctx,
		postgres.Config{
			Connection: postgres.ConnectionConfig{
				Host:     parsed.Hostname(),
				Port:     port,
				Database: name,
				User:     parsed.User.Username(),
				Password: password,
				SSLMode:  "disable",
			},
			MaxConns:          8,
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
	return &database{
		client:       client,
		tx:           txmanager.New[pgx.Tx](client),
		applications: ar.NewPostgresRepository(client),
		interviews:   ir.NewPostgresRepository(client),
		offers:       or.NewPostgresRepository(client),
		outbox:       er.NewPostgresRepository(client),
		now:          time.Now().UTC().Truncate(time.Microsecond),
		actor:        uuid.New(),
	}
}

func (d *database) application(t *testing.T) *a.JobApplication {
	t.Helper()
	entity, err := a.New(uuid.New(), uuid.New(), uuid.New(), d.actor, d.now)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.tx.Do(t.Context(), func(ctx context.Context) error { return d.applications.Create(ctx, entity) }); err != nil {
		t.Fatal(err)
	}
	return entity
}

func (d *database) interview(t *testing.T, app uuid.UUID, feedback bool) *i.Interview {
	t.Helper()
	entity, err := i.Schedule(
		uuid.New(),
		app,
		i.TypeTechnical,
		i.FormatOnsite,
		d.now.Add(time.Hour),
		d.now.Add(2*time.Hour),
		[]i.Participant{{UserID: d.actor, Role: i.RoleInterviewer}, {UserID: uuid.New(), Role: i.RoleObserver}},
		"Office",
		d.now,
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.tx.Do(t.Context(), func(ctx context.Context) error { return d.interviews.Create(ctx, entity) }); err != nil {
		t.Fatal(err)
	}
	if feedback {
		fb, err := i.NewFeedback(d.actor, 4, "good", d.now)
		if err != nil {
			t.Fatal(err)
		}
		if err := entity.SubmitFeedback(fb, d.now); err != nil {
			t.Fatal(err)
		}
		if err := d.tx.Do(t.Context(), func(ctx context.Context) error { return d.interviews.Update(ctx, entity, 1) }); err != nil {
			t.Fatal(err)
		}
		if err := entity.Complete(d.now); err != nil {
			t.Fatal(err)
		}
		if err := d.tx.Do(t.Context(), func(ctx context.Context) error { return d.interviews.Update(ctx, entity, 2) }); err != nil {
			t.Fatal(err)
		}
	}
	return entity
}

func TestApplicationCreate(t *testing.T) {
	for _, tc := range []struct {
		name      string
		duplicate bool
		terminal  bool
		want      error
	}{
		{name: "round trip"},
		{name: "active uniqueness", duplicate: true, want: a.ErrActiveApplicationExists},
		{name: "terminal application permits reapplication", duplicate: true, terminal: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			original := d.application(t)
			entity := original
			if tc.terminal {
				reason, err := a.NewRejectReason(a.RejectCodeNotQualified, "")
				if err != nil {
					t.Fatal(err)
				}
				if err := original.Reject(reason, d.actor, d.now); err != nil {
					t.Fatal(err)
				}
				if err := d.tx.Do(t.Context(), func(ctx context.Context) error { return d.applications.Update(ctx, original, 1) }); err != nil {
					t.Fatal(err)
				}
			}
			if tc.duplicate {
				var err error
				entity, err = a.New(uuid.New(), original.VacancyID, original.CandidateID, d.actor, d.now)
				if err != nil {
					t.Fatal(err)
				}
				err = d.tx.Do(t.Context(), func(ctx context.Context) error { return d.applications.Create(ctx, entity) })
				if !errors.Is(err, tc.want) {
					t.Fatalf("error=%v, want=%v", err, tc.want)
				}
				if tc.want != nil {
					return
				}
			}
			loaded, err := d.applications.GetByID(t.Context(), entity.ID)
			if err != nil || loaded.ID != entity.ID || loaded.CurrentStage != a.StageApplied || loaded.History != nil {
				t.Fatalf("round trip: %v, %v", loaded, err)
			}
			history, err := d.applications.History(t.Context(), entity.ID)
			if err != nil || len(history) != 1 || !history[0].IsInitial() || history[0].ID != entity.History[0].ID {
				t.Fatalf("history: %v, %v", history, err)
			}
			active, err := d.applications.GetActiveByCandidateAndVacancy(t.Context(), entity.CandidateID, entity.VacancyID)
			if err != nil || active.ID != entity.ID {
				t.Fatalf("active: %v, %v", active, err)
			}
		})
	}
}

func TestApplicationUpdate(t *testing.T) {
	for _, tc := range []struct {
		name  string
		stale bool
	}{{"success", false}, {"stale CAS", true}} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			entity := d.application(t)
			loaded, err := d.applications.GetByID(t.Context(), entity.ID)
			if err != nil {
				t.Fatal(err)
			}
			stale, err := d.applications.GetByID(t.Context(), entity.ID)
			if err != nil {
				t.Fatal(err)
			}
			if err := loaded.ChangeStage(a.StageScreening, d.actor, "screen", d.now); err != nil {
				t.Fatal(err)
			}
			if err := d.tx.Do(t.Context(), func(ctx context.Context) error { return d.applications.Update(ctx, loaded, 1) }); err != nil {
				t.Fatal(err)
			}
			if tc.stale {
				if err := stale.ChangeStage(a.StageScreening, d.actor, "lost", d.now); err != nil {
					t.Fatal(err)
				}
				err = d.tx.Do(t.Context(), func(ctx context.Context) error { return d.applications.Update(ctx, stale, 1) })
				if !errors.Is(err, a.ErrVersionConflict) {
					t.Fatal(err)
				}
			}
			history, err := d.applications.History(t.Context(), entity.ID)
			if err != nil || len(history) != 2 || history[1].Reason != "screen" {
				t.Fatalf("history changed: %v, %v", history, err)
			}
		})
	}
}

func TestInterviewRead(t *testing.T) {
	for _, tc := range []struct {
		name     string
		feedback bool
	}{{"participants", false}, {"participants and feedback", true}} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			app := d.application(t)
			first := d.interview(t, app.ID, tc.feedback)
			second := d.interview(t, app.ID, false)
			loaded, err := d.interviews.GetByID(t.Context(), first.ID)
			if err != nil || len(loaded.Participants) != 2 {
				t.Fatalf("interview: %v, %v", loaded, err)
			}
			want := 0
			if tc.feedback {
				want = 1
			}
			if len(loaded.Feedbacks) != want {
				t.Fatal("feedback was duplicated or lost")
			}
			list, err := d.interviews.ListByApplicationID(t.Context(), app.ID)
			if err != nil || len(list) != 2 {
				t.Fatalf("list: %v, %v", list, err)
			}
			for _, it := range list {
				if len(it.Participants) != 2 {
					t.Fatal("join multiplied participants")
				}
				if it.ID == second.ID && len(it.Feedbacks) != 0 {
					t.Fatal("feedback leaked from another interview")
				}
			}
		})
	}
}

func TestInterviewCreate(t *testing.T) {
	for _, tc := range []struct {
		name          string
		duplicate     bool
		missingParent bool
		want          error
	}{
		{name: "duplicate participant is atomic", duplicate: true, want: repository.ErrAlreadyExists},
		{name: "missing parent", missingParent: true, want: repository.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			app := d.application(t)
			entity, err := i.Schedule(
				uuid.New(),
				app.ID,
				i.TypeTechnical,
				i.FormatOnsite,
				d.now,
				d.now.Add(time.Hour),
				[]i.Participant{{UserID: d.actor, Role: i.RoleInterviewer}},
				"Office",
				d.now,
			)
			if err != nil {
				t.Fatal(err)
			}
			if tc.duplicate {
				entity.Participants = append(entity.Participants, entity.Participants[0])
			}
			if tc.missingParent {
				entity.ApplicationID = uuid.New()
			}
			err = d.tx.Do(t.Context(), func(ctx context.Context) error { return d.interviews.Create(ctx, entity) })
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v, want=%v", err, tc.want)
			}
			var pg *pgconn.PgError
			if errors.As(err, &pg) {
				t.Fatal("driver error leaked")
			}
			_, err = d.interviews.GetByID(t.Context(), entity.ID)
			if !errors.Is(err, i.ErrNotFound) {
				t.Fatalf("failed insert left root: %v", err)
			}
		})
	}
}

func TestInterviewUpdate(t *testing.T) {
	for _, tc := range []struct {
		name  string
		stale bool
	}{{"feedback and status", false}, {"stale CAS", true}} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			app := d.application(t)
			original := d.interview(t, app.ID, false)
			entity, err := d.interviews.GetByID(t.Context(), original.ID)
			if err != nil {
				t.Fatal(err)
			}
			fb, err := i.NewFeedback(d.actor, 5, "Strong", d.now)
			if err != nil {
				t.Fatal(err)
			}
			if err := entity.SubmitFeedback(fb, d.now); err != nil {
				t.Fatal(err)
			}
			if err := d.tx.Do(t.Context(), func(ctx context.Context) error { return d.interviews.Update(ctx, entity, 1) }); err != nil {
				t.Fatal(err)
			}
			if tc.stale {
				if err := original.Cancel("stale", d.now); err != nil {
					t.Fatal(err)
				}
				err = d.tx.Do(t.Context(), func(ctx context.Context) error { return d.interviews.Update(ctx, original, 1) })
				if !errors.Is(err, i.ErrVersionConflict) {
					t.Fatal(err)
				}
			} else {
				if err := entity.Complete(d.now); err != nil {
					t.Fatal(err)
				}
				if err := d.tx.Do(t.Context(), func(ctx context.Context) error { return d.interviews.Update(ctx, entity, 2) }); err != nil {
					t.Fatal(err)
				}
			}
			loaded, err := d.interviews.GetByID(t.Context(), entity.ID)
			if err != nil || len(loaded.Feedbacks) != 1 || loaded.Feedbacks[0].Notes != "Strong" {
				t.Fatalf("feedback: %v, %v", loaded, err)
			}
		})
	}
}

func TestOfferCreate(t *testing.T) {
	for _, tc := range []struct {
		name      string
		duplicate bool
	}{{"round trip", false}, {"active uniqueness", true}} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			app := d.application(t)
			entity, err := o.Create(uuid.New(), app.ID, 100, o.CurrencyRUB, "Senior", d.now.Add(48*time.Hour), d.now)
			if err != nil {
				t.Fatal(err)
			}
			if err := d.tx.Do(t.Context(), func(ctx context.Context) error { return d.offers.Create(ctx, entity) }); err != nil {
				t.Fatal(err)
			}
			if tc.duplicate {
				other := *entity
				other.ID = uuid.New()
				err = d.tx.Do(t.Context(), func(ctx context.Context) error { return d.offers.Create(ctx, &other) })
				if !errors.Is(err, o.ErrActiveOfferExists) {
					t.Fatal(err)
				}
			}
			loaded, err := d.offers.GetActiveByApplicationID(t.Context(), app.ID)
			if err != nil || loaded.ID != entity.ID || loaded.Compensation != 100 || loaded.Currency != o.CurrencyRUB {
				t.Fatalf("offer: %v, %v", loaded, err)
			}
		})
	}
}

func TestOutboxSave(t *testing.T) {
	for _, tc := range []struct {
		name      string
		duplicate bool
		invalid   bool
		want      error
	}{
		{name: "round trip"},
		{name: "duplicate event", duplicate: true, want: repository.ErrAlreadyExists},
		{name: "invalid JSON", invalid: true, want: repository.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			app := d.application(t)
			message, err := events.NewFactory(testutil.IDs{}).Create(
				a.EventTypeApplicationApplied,
				a.AggregateTypeJobApplication,
				app.ID,
				&app.Version,
				a.ApplicationAppliedPayload{ApplicationID: app.ID},
				d.now,
			)
			if err != nil {
				t.Fatal(err)
			}
			if tc.invalid {
				message.Payload = []byte("invalid")
			}
			err = d.tx.Do(t.Context(), func(ctx context.Context) error { return d.outbox.Save(ctx, message) })
			if tc.duplicate {
				if err != nil {
					t.Fatal(err)
				}
				message.ID = uuid.New()
				err = d.tx.Do(t.Context(), func(ctx context.Context) error { return d.outbox.Save(ctx, message) })
			}
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v, want=%v", err, tc.want)
			}
			var count int
			if err := d.client.Executor(t.Context()).QueryRow(t.Context(), "SELECT count(*) FROM public.outbox_messages").Scan(&count); err != nil {
				t.Fatal(err)
			}
			want := 1
			if tc.invalid {
				want = 0
			}
			if count != want {
				t.Fatal("outbox count changed")
			}
		})
	}
}

type failingOutbox struct {
	repository *er.PostgresRepository
	calls      int
}

func (f *failingOutbox) Save(ctx context.Context, message e.Message) error {
	f.calls++
	if f.calls == 2 {
		return fmt.Errorf("second event: %w", repository.ErrUnavailable)
	}
	return f.repository.Save(ctx, message)
}

func TestCreateOfferTransaction(t *testing.T) {
	for _, tc := range []struct {
		name string
		fail bool
	}{{"commit roots and events", false}, {"rollback second event", true}} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			app := d.application(t)
			for _, stage := range []a.PipelineStage{a.StageScreening, a.StageInterview} {
				before := app.Version
				if err := app.ChangeStage(stage, d.actor, "", d.now); err != nil {
					t.Fatal(err)
				}
				if err := d.tx.Do(t.Context(), func(ctx context.Context) error { return d.applications.Update(ctx, app, before) }); err != nil {
					t.Fatal(err)
				}
			}
			d.interview(t, app.ID, true)
			var outbox offeruc.OutboxRepository = d.outbox
			if tc.fail {
				outbox = &failingOutbox{repository: d.outbox}
			}
			service, err := offeruc.NewService(
				d.offers,
				d.applications,
				outbox,
				&testutil.Authorization{},
				d.tx,
				events.NewFactory(testutil.IDs{}),
				&testutil.Clock{Time: d.now},
				testutil.IDs{},
				d.interviews,
				policy.NewOfferEligibilityPolicy(),
			)
			if err != nil {
				t.Fatal(err)
			}
			_, err = service.CreateOffer(t.Context(), app.ID, d.actor, app.Version, 100, o.CurrencyRUB, "Senior", d.now.Add(48*time.Hour))
			if tc.fail {
				if !apperr.IsType(err, apperr.TypeUnavailable) {
					t.Fatal(err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			loaded, err := d.applications.GetByID(t.Context(), app.ID)
			if err != nil {
				t.Fatal(err)
			}
			var offers, eventCount int
			if err := d.client.Executor(t.Context()).QueryRow(
				t.Context(),
				"SELECT (SELECT count(*) FROM public.job_offers), (SELECT count(*) FROM public.outbox_messages)",
			).Scan(&offers, &eventCount); err != nil {
				t.Fatal(err)
			}
			if tc.fail {
				if loaded.CurrentStage != a.StageInterview || loaded.Version != app.Version || offers != 0 || eventCount != 0 {
					t.Fatal("transaction left partial state")
				}
			} else if loaded.CurrentStage != a.StageOfferPending || offers != 1 || eventCount != 2 {
				t.Fatal("transaction lost roots or events")
			}
		})
	}
}

func TestApplyVacancyConcurrent(t *testing.T) {
	for _, tc := range []struct {
		name    string
		workers int
	}{{"two requests", 2}, {"several requests", 5}} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			service, err := applicationuc.NewService(
				d.applications,
				d.interviews,
				d.outbox,
				&testutil.Authorization{},
				policy.NewOfferEligibilityPolicy(),
				d.tx,
				events.NewFactory(testutil.IDs{}),
				&testutil.Clock{Time: d.now},
				testutil.IDs{},
				testutil.Eligibility{},
			)
			if err != nil {
				t.Fatal(err)
			}
			vacancy, candidate := uuid.New(), uuid.New()
			start := make(chan struct{})
			results := make(chan error, tc.workers)
			for worker := 0; worker < tc.workers; worker++ {
				go func() {
					<-start
					_, err := service.ApplyVacancy(t.Context(), vacancy, candidate, d.actor, a.Submission{})
					results <- err
				}()
			}
			close(start)
			successes := 0
			for worker := 0; worker < tc.workers; worker++ {
				err := <-results
				if err == nil {
					successes++
				} else if !apperr.IsType(err, apperr.TypeConflict) {
					t.Errorf("unexpected error: %v", err)
				}
			}
			if successes != 1 {
				t.Fatalf("created %d applications", successes)
			}
			var applications, history, eventCount int
			if err := d.client.Executor(t.Context()).QueryRow(
				t.Context(),
				"SELECT (SELECT count(*) FROM public.applications),(SELECT count(*) FROM public.stage_transitions),(SELECT count(*) FROM public.outbox_messages)",
			).Scan(&applications, &history, &eventCount); err != nil {
				t.Fatal(err)
			}
			if applications != 1 || history != 1 || eventCount != 1 {
				t.Fatal("duplicate creation was committed")
			}
		})
	}
}

func TestAcceptOfferConcurrent(t *testing.T) {
	for _, tc := range []struct {
		name       string
		expired    bool
		wantStatus o.OfferStatus
		wantStage  a.PipelineStage
		wantEvents int
	}{
		{"same offer accepted once", false, o.StatusAccepted, a.StageOfferAccepted, 2},
		{"expiry and acceptance at deadline", true, o.StatusExpired, a.StageOfferPending, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			app := d.application(t)
			for _, stage := range []a.PipelineStage{a.StageScreening, a.StageInterview, a.StageOfferPending} {
				before := app.Version
				if err := app.ChangeStage(stage, d.actor, "", d.now); err != nil {
					t.Fatal(err)
				}
				if err := d.tx.Do(t.Context(), func(ctx context.Context) error { return d.applications.Update(ctx, app, before) }); err != nil {
					t.Fatal(err)
				}
			}
			offer, err := o.Create(uuid.New(), app.ID, 100, o.CurrencyRUB, "Senior", d.now.Add(48*time.Hour), d.now)
			if err != nil {
				t.Fatal(err)
			}
			if err := d.tx.Do(t.Context(), func(ctx context.Context) error { return d.offers.Create(ctx, offer) }); err != nil {
				t.Fatal(err)
			}
			if err := offer.Send(d.now); err != nil {
				t.Fatal(err)
			}
			if err := d.tx.Do(t.Context(), func(ctx context.Context) error { return d.offers.Update(ctx, offer, 1) }); err != nil {
				t.Fatal(err)
			}
			clock := &testutil.Clock{Time: d.now}
			if tc.expired {
				clock.Time = offer.ExpiresAt
			}
			service, err := offeruc.NewService(
				d.offers,
				d.applications,
				d.outbox,
				&testutil.Authorization{},
				d.tx,
				events.NewFactory(testutil.IDs{}),
				clock,
				testutil.IDs{},
				d.interviews,
				policy.NewOfferEligibilityPolicy(),
			)
			if err != nil {
				t.Fatal(err)
			}
			start := make(chan struct{})
			results := make(chan error, 2)
			for worker := 0; worker < 2; worker++ {
				go func(worker int) {
					<-start
					if tc.expired && worker == 1 {
						results <- service.ExpireOffer(t.Context(), offer.ID, offer.Version)
						return
					}
					results <- service.AcceptOffer(t.Context(), offer.ID, d.actor, offer.Version, app.Version)
				}(worker)
			}
			close(start)
			successes := 0
			for worker := 0; worker < 2; worker++ {
				err := <-results
				if err == nil {
					successes++
				} else if !apperr.IsType(err, apperr.TypeAborted) && !apperr.IsType(err, apperr.TypeConflict) {
					t.Errorf("unexpected error: %v", err)
				}
			}
			if successes != 1 {
				t.Fatalf("successful decisions: %d", successes)
			}
			loaded, err := d.offers.GetByApplicationID(t.Context(), app.ID)
			if err != nil || loaded.Status != tc.wantStatus {
				t.Fatalf("offer=%v, error=%v", loaded, err)
			}
			current, err := d.applications.GetByID(t.Context(), app.ID)
			if err != nil || current.CurrentStage != tc.wantStage {
				t.Fatalf("application=%v, error=%v", current, err)
			}
			var count int
			if err := d.client.Executor(t.Context()).QueryRow(t.Context(), "SELECT count(*) FROM public.outbox_messages").Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != tc.wantEvents {
				t.Fatal("concurrent decisions duplicated events")
			}
		})
	}
}

func TestMissingRecords(t *testing.T) {
	for _, tc := range []struct {
		name string
		read func(context.Context, *database, uuid.UUID) error
		want error
	}{
		{
			"application",
			func(ctx context.Context, d *database, id uuid.UUID) error {
				_, err := d.applications.GetByID(ctx, id)
				return err
			},
			a.ErrNotFound,
		},
		{
			"interview",
			func(ctx context.Context, d *database, id uuid.UUID) error {
				_, err := d.interviews.GetByID(ctx, id)
				return err
			},
			i.ErrNotFound,
		},
		{
			"offer",
			func(ctx context.Context, d *database, id uuid.UUID) error {
				_, err := d.offers.GetByID(ctx, id)
				return err
			},
			o.ErrNotFound,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			err := tc.read(t.Context(), d, uuid.New())
			if !errors.Is(err, tc.want) || errors.Is(err, pgx.ErrNoRows) {
				t.Fatalf("storage error not translated: %v", err)
			}
		})
	}
}
