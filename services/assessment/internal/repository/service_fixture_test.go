package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	"github.com/krackl1n/careeria/retry"
	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/access"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/assessmenttype"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/task"
	"github.com/krackl1n/careeria/services/assessment/internal/integrations/creationretry"
	"github.com/krackl1n/careeria/services/assessment/internal/integrations/events"
	"github.com/krackl1n/careeria/services/assessment/internal/integrations/requesthash"
	"github.com/krackl1n/careeria/services/assessment/internal/integrations/runnerretry"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/assessmenttemplate"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/runnerdispatch"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/sessionexecution"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/sessionexpiry"
	"github.com/krackl1n/careeria/txmanager"
)

type serviceClock struct{ value time.Time }

func (c *serviceClock) Now() time.Time { return c.value }

type serviceIDs struct{}

func (serviceIDs) New() uuid.UUID { return uuid.New() }

type externalServices struct {
	t                    *testing.T
	recruiter            uuid.UUID
	candidateIdentity    uuid.UUID
	candidateProfile     uuid.UUID
	company              uuid.UUID
	application          uuid.UUID
	reviewers            []uuid.UUID
	denied               bool
	unavailable          bool
	invalidApplication   bool
	missingFile          bool
	submitStatus         submission.Status
	pollStatus           submission.Status
	runnerError          error
	wrongOperation       bool
	invalidPollOperation uuid.UUID
	submitCalls          int
	pollCalls            int
	onFiles              func()
	onSubmit             func()
}

func (f *externalServices) outside(ctx context.Context) {
	f.t.Helper()
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); ok {
		f.t.Fatal("external dependency invoked inside SQL transaction")
	}
}

func (f *externalServices) Authorize(ctx context.Context, actor uuid.UUID, scope access.Scope, action access.Action) error {
	f.outside(ctx)
	if f.unavailable {
		return errors.New("identity unavailable")
	}
	if f.denied {
		return domain.ErrForbidden
	}
	if actor == f.recruiter {
		return nil
	}
	reviewer := false
	for _, id := range f.reviewers {
		if id == actor {
			reviewer = true
		}
	}
	switch action {
	case access.ExecuteSession:
		if actor == f.candidateIdentity && scope.CandidateID == f.candidateProfile {
			return nil
		}
	case access.ViewSession, access.JoinLiveCoding:
		if actor == f.candidateIdentity && scope.CandidateID == f.candidateProfile || reviewer {
			return nil
		}
	case access.ReviewSession:
		if reviewer {
			return nil
		}
	}
	return domain.ErrForbidden
}

func (f *externalServices) OwnedCandidateID(ctx context.Context, actor uuid.UUID) (uuid.UUID, error) {
	f.outside(ctx)
	if actor == f.candidateIdentity {
		return f.candidateProfile, nil
	}
	return uuid.Nil, domain.ErrNotFound
}

func (f *externalServices) RequireCandidate(ctx context.Context, company, application, candidate uuid.UUID) error {
	f.outside(ctx)
	if f.invalidApplication || company != f.company || application != f.application || candidate != f.candidateProfile {
		return domain.ErrScope
	}
	return nil
}

func (f *externalServices) RequireActive(ctx context.Context, ids []uuid.UUID) error {
	f.outside(ctx)
	for _, id := range ids {
		found := false
		for _, reviewer := range f.reviewers {
			if id == reviewer {
				found = true
			}
		}
		if !found {
			return domain.ErrNotFound
		}
	}
	return nil
}

func (f *externalServices) Supported(ctx context.Context) ([]string, error) {
	f.outside(ctx)
	return []string{"go", "python"}, nil
}

func (f *externalServices) RequireRetained(ctx context.Context, company, revision uuid.UUID, ids []uuid.UUID) error {
	f.outside(ctx)
	if f.onFiles != nil {
		f.onFiles()
	}
	if f.missingFile {
		return domain.ErrNotReady
	}
	return nil
}

func (f *externalServices) IssueAccess(ctx context.Context, sessionID, actor uuid.UUID, expires time.Time) (readmodel.LiveCodingAccess, error) {
	f.outside(ctx)
	return readmodel.LiveCodingAccess{
		ServerURL:        "wss://live.example",
		RoomName:         sessionID.String(),
		ParticipantToken: "opaque-token",
		ExpiresAt:        expires,
	}, nil
}

func (f *externalServices) Submit(ctx context.Context, attempt *submission.Submission, fileID uuid.UUID) (submission.Observation, error) {
	f.outside(ctx)
	f.submitCalls++
	if f.onSubmit != nil {
		f.onSubmit()
	}
	id := attempt.RunnerOperationID
	if f.wrongOperation {
		id = uuid.New()
	}
	return submission.Observation{OperationID: id, Status: f.submitStatus}, f.runnerError
}

func (f *externalServices) Poll(ctx context.Context, operationID uuid.UUID) (submission.Observation, error) {
	f.outside(ctx)
	f.pollCalls++
	id := operationID
	if f.wrongOperation || operationID == f.invalidPollOperation {
		id = uuid.New()
	}
	return submission.Observation{OperationID: id, Status: f.pollStatus}, f.runnerError
}

type services struct {
	d         *database
	external  *externalServices
	clock     *serviceClock
	templates *assessmenttemplate.Service
	sessions  *sessionexecution.Service
	runner    *runnerdispatch.Service
	expiry    *sessionexpiry.Service
	encoder   assessmenttemplate.EventEncoder
}

func newServices(t *testing.T) *services {
	t.Helper()
	d := newDatabase(t)
	external := &externalServices{
		t:                 t,
		recruiter:         uuid.New(),
		candidateIdentity: uuid.New(),
		candidateProfile:  uuid.New(),
		company:           uuid.New(),
		application:       uuid.New(),
		reviewers:         []uuid.UUID{uuid.New(), uuid.New()},
		submitStatus:      submission.Running,
		pollStatus:        submission.Passed,
	}
	f := &services{
		d:        d,
		external: external,
		clock:    &serviceClock{value: d.now},
		encoder:  events.Encoder{},
	}
	f.build(t)
	return f
}

func (f *services) build(t *testing.T) {
	t.Helper()
	d := f.d
	ext := f.external
	ids := serviceIDs{}
	creation := creationretry.Retry{MaxAttempts: 3}
	hasher := requesthash.Hasher{}
	var err error
	f.templates, err = assessmenttemplate.NewService(
		d.templates, d.revisions, d.requests, d.outbox, d.tx,
		ext, ext, ext, registry(t), f.clock, ids, f.encoder, hasher, creation,
	)
	requireError(t, err, nil)

	f.sessions, err = sessionexecution.NewService(
		d.templates, d.revisions, d.sessions, d.submissions, d.reviews, d.jobs,
		d.requests, d.views, d.outbox, d.tx, ext, ext, ext, ext, ext,
		registry(t), f.clock, ids, f.encoder, hasher, creation, time.Hour,
	)
	requireError(t, err, nil)

	f.runner, err = runnerdispatch.NewService(
		d.jobs, d.submissions, ext, runnerretry.Schedule{Backoff: retry.NoBackoff},
		d.outbox, d.tx, f.clock, ids, f.encoder, time.Minute, 3,
	)
	requireError(t, err, nil)

	f.expiry, err = sessionexpiry.NewService(d.sessions, d.outbox, d.tx, f.clock, ids, f.encoder)
	requireError(t, err, nil)
}

func (f *services) published(t *testing.T, manual bool) *revision.Revision {
	t.Helper()
	policy, err := grading.NewStrictAuto("v1")
	requireError(t, err, nil)
	kind := assessmenttype.PracticalCode
	if manual {
		policy, err = grading.NewLiveCodingRubric("v1", []grading.Criterion{{Key: "quality", Title: "Quality", Weight: 10000}})
		requireError(t, err, nil)
		kind = assessmenttype.LiveCoding
	}
	config := revision.Configuration{
		AssessmentType:      kind,
		ScoringPolicy:       policy,
		TimeLimit:           10 * time.Minute,
		PassingThreshold:    7000,
		HasPassingThreshold: true,
	}
	parent, source, err := f.templates.CreateTemplate(t.Context(), f.external.recruiter, f.external.company, uuid.New(), "Service assessment", config)
	requireError(t, err, nil)
	item, err := task.New(uuid.New(), source.ID, "Task", "Solve", uuid.New(), 10000, 0, []string{"go"})
	requireError(t, err, nil)
	source, err = f.templates.UpdateRevision(t.Context(), f.external.recruiter, parent.ID, source.ID, source.Version, config, []task.Task{item})
	requireError(t, err, nil)
	source, err = f.templates.PublishRevision(t.Context(), f.external.recruiter, parent.ID, source.ID, source.Version)
	requireError(t, err, nil)
	return source
}

func requireApplicationError(t *testing.T, err error, kind apperr.Kind, code string) {
	t.Helper()
	var app *apperr.Error
	if !errors.As(err, &app) {
		t.Fatalf("application error missing: %v", err)
	}
	if app.Category() != string(kind) || code != "" && app.Code() != code {
		t.Fatalf("error category=%s code=%s want=%s %s: %v", app.Category(), app.Code(), kind, code, err)
	}
}
