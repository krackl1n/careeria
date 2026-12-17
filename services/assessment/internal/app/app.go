package app

import (
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/krackl1n/careeria/clock"
	"github.com/krackl1n/careeria/idgen"
	"github.com/krackl1n/careeria/retry"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/scoring"
	"github.com/krackl1n/careeria/services/assessment/internal/integrations/creationretry"
	"github.com/krackl1n/careeria/services/assessment/internal/integrations/events"
	"github.com/krackl1n/careeria/services/assessment/internal/integrations/requesthash"
	"github.com/krackl1n/careeria/services/assessment/internal/integrations/runnerretry"
	"github.com/krackl1n/careeria/services/assessment/internal/repository/assessmentview"
	"github.com/krackl1n/careeria/services/assessment/internal/repository/creationrequest"
	"github.com/krackl1n/careeria/services/assessment/internal/repository/outbox"
	"github.com/krackl1n/careeria/services/assessment/internal/repository/review"
	"github.com/krackl1n/careeria/services/assessment/internal/repository/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/repository/runnerjob"
	"github.com/krackl1n/careeria/services/assessment/internal/repository/session"
	"github.com/krackl1n/careeria/services/assessment/internal/repository/submission"
	"github.com/krackl1n/careeria/services/assessment/internal/repository/template"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/assessmenttemplate"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/runnerdispatch"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/sessionexecution"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/sessionexpiry"
	"github.com/krackl1n/careeria/txmanager"
)

type App struct {
	dependencies *Dependencies
	templates    *assessmenttemplate.Service
	sessions     *sessionexecution.Service
	expiry       *sessionexpiry.Service
	dispatch     *runnerdispatch.Service
}

func New(d *Dependencies) (*App, error) {
	if d == nil || d.Postgres == nil {
		return nil, fmt.Errorf("assessment dependencies and PostgreSQL are required")
	}

	transactions := txmanager.New[pgx.Tx](d.Postgres)
	templates := template.NewPostgresRepository(d.Postgres)
	revisions := revision.NewPostgresRepository(d.Postgres)
	sessions := session.NewPostgresRepository(d.Postgres)
	submissions := submission.NewPostgresRepository(d.Postgres)
	reviews := review.NewPostgresRepository(d.Postgres)
	jobs := runnerjob.NewPostgresRepository(d.Postgres)
	requests := creationrequest.NewPostgresRepository(d.Postgres)
	views := assessmentview.NewPostgresRepository(d.Postgres)
	queue := outbox.NewPostgresRepository(d.Postgres)

	registry, err := scoring.NewRegistry(scoring.StrictAutoV1{}, scoring.WeightedV1{}, scoring.LiveCodingRubricV1{})
	if err != nil {
		return nil, fmt.Errorf("initialize assessment scoring: %w", err)
	}
	system := clock.New()
	ids := idgen.NewUUID()
	encoder := events.Encoder{}
	hasher := requesthash.Hasher{}
	creation := creationretry.Retry{MaxAttempts: d.Config.CreationAttempts}

	a := &App{dependencies: d}
	a.templates, err = assessmenttemplate.NewService(
		templates, revisions, requests, queue, transactions, d.Authorizer, d.Files, d.Runner,
		registry, system, ids, encoder, hasher, creation,
	)
	if err != nil {
		return nil, fmt.Errorf("initialize template service: %w", err)
	}
	a.sessions, err = sessionexecution.NewService(
		templates, revisions, sessions, submissions, reviews, jobs, requests, views, queue, transactions,
		d.Authorizer, d.Candidates, d.Applications, d.Identities, d.LiveCoding,
		registry, system, ids, encoder, hasher, creation, d.Config.LiveKit.TokenTTL,
	)
	if err != nil {
		return nil, fmt.Errorf("initialize session service: %w", err)
	}

	a.expiry, err = sessionexpiry.NewService(sessions, queue, transactions, system, ids, encoder)
	if err != nil {
		return nil, fmt.Errorf("initialize session expiry: %w", err)
	}

	if d.Config.RunnerEnabled() {
		cfg := d.Config.Runner
		schedule := runnerretry.Schedule{Backoff: retry.Exponential(cfg.RetryBase, cfg.RetryMax)}
		a.dispatch, err = runnerdispatch.NewService(
			jobs, submissions, d.Runner, schedule, queue, transactions, system, ids, encoder, cfg.Lease, cfg.MaxAttempts,
		)
		if err != nil {
			return nil, fmt.Errorf("initialize runner dispatcher: %w", err)
		}
	}
	return a, nil
}
