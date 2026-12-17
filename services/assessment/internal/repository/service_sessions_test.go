package repository_test

import (
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func TestSessionDeadlinesWithoutExpiryWorker(t *testing.T) {
	for _, tc := range []struct {
		name  string
		start bool
	}{
		{name: "start exactly at valid_until"},
		{name: "execution exactly at expires_at", start: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newServices(t)
			ctx := t.Context()
			ext := f.external
			source := f.published(t, true)
			current, err := f.sessions.AssignAssessment(
				ctx, ext.recruiter, source.ID, ext.candidateProfile, ext.application,
				uuid.New(), ext.reviewers, f.clock.value.Add(time.Hour),
			)
			requireError(t, err, nil)

			if tc.start {
				details, err := f.sessions.StartSession(ctx, ext.candidateIdentity, current.ID, current.Version)
				requireError(t, err, nil)
				current = details.Session
				f.clock.value = current.ExpiresAt

				_, _, err = f.sessions.SubmitTaskSolution(
					ctx, ext.candidateIdentity, current.ID, source.Tasks[0].ID(),
					uuid.New(), current.Version, "go", "code",
				)
				requireApplicationError(t, err, apperr.FailedPrecondition, "assessment_expired")

				_, err = f.sessions.InitializeLiveCoding(ctx, ext.reviewers[0], current.ID)
				requireApplicationError(t, err, apperr.FailedPrecondition, "assessment_expired")

				_, err = f.sessions.FinalizeSession(ctx, ext.candidateIdentity, current.ID, current.Version)
				requireApplicationError(t, err, apperr.FailedPrecondition, "assessment_expired")
			} else {
				f.clock.value = current.ValidUntil
				_, err = f.sessions.StartSession(ctx, ext.candidateIdentity, current.ID, current.Version)
				requireApplicationError(t, err, apperr.FailedPrecondition, "assessment_expired")
			}

			stored, err := f.d.sessions.GetByID(ctx, current.ID)
			requireError(t, err, nil)
			if stored.Status != current.Status || stored.Version != current.Version {
				t.Fatal("late operation mutated the session")
			}
		})
	}
}

func TestSubmitTaskSolutionConcurrent(t *testing.T) {
	for _, tc := range []struct {
		name      string
		finalize  bool
		changeKey bool
	}{
		{name: "same key returns one submission"},
		{name: "two distinct submissions share one expected version", changeKey: true},
		{name: "solution races with finalization", finalize: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newServices(t)
			ctx := t.Context()
			ext := f.external
			source := f.published(t, false)
			assigned, err := f.sessions.AssignAssessment(
				ctx, ext.recruiter, source.ID, ext.candidateProfile, ext.application,
				uuid.New(), nil, f.clock.value.Add(time.Hour),
			)
			requireError(t, err, nil)
			details, err := f.sessions.StartSession(ctx, ext.candidateIdentity, assigned.ID, assigned.Version)
			requireError(t, err, nil)

			current := details.Session
			key := uuid.New()
			start := make(chan struct{})
			var ids [2]uuid.UUID
			var errs [2]error
			var wg sync.WaitGroup
			for i := range 2 {
				wg.Go(func() {
					<-start
					if i == 1 && tc.finalize {
						_, errs[i] = f.sessions.FinalizeSession(ctx, ext.candidateIdentity, current.ID, current.Version)
						return
					}

					request := key
					if i == 1 && tc.changeKey {
						request = uuid.New()
					}

					attempt, _, err := f.sessions.SubmitTaskSolution(
						ctx, ext.candidateIdentity, current.ID, source.Tasks[0].ID(),
						request, current.Version, "go", "code",
					)
					ids[i], errs[i] = attempt.ID, err
				})
			}
			close(start)
			wg.Wait()

			if tc.changeKey || tc.finalize {
				if (errs[0] == nil) == (errs[1] == nil) {
					t.Fatalf("expected a single successful transition, got %v", errs)
				}
				for _, err := range errs {
					if err != nil {
						requireApplicationError(t, err, apperr.Aborted, "assessment_version_conflict")
					}
				}
			} else {
				requireError(t, errs[0], nil)
				requireError(t, errs[1], nil)
				if ids[0] == uuid.Nil || ids[0] != ids[1] {
					t.Fatalf("different submission IDs for one request: %v", ids)
				}
			}

			stored, err := f.d.sessions.GetByID(ctx, current.ID)
			requireError(t, err, nil)
			if stored.Version != current.Version+1 {
				t.Fatalf("session version=%d", stored.Version)
			}

			const query = `
SELECT
    (SELECT count(*) FROM public.task_submissions),
    (SELECT count(*) FROM public.runner_jobs),
    (SELECT count(*) FROM public.outbox_messages WHERE event_type='TaskSolutionSubmitted')
`
			var attempts, jobs, events int
			err = f.d.client.Executor(ctx).QueryRow(ctx, query).Scan(&attempts, &jobs, &events)
			requireError(t, err, nil)
			expected := 1
			if stored.Status == session.Submitted {
				expected = 0
			}
			if attempts != expected || jobs != expected || events != expected {
				t.Fatalf("attempts=%d jobs=%d events=%d expected=%d", attempts, jobs, events, expected)
			}
		})
	}
}

func TestCalculateSessionScoreConcurrent(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status submission.Status
		want   uint32
	}{
		{name: "immediate success", status: submission.Passed, want: 10000},
		{name: "compilation error", status: submission.CompilationError, want: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newServices(t)
			ctx := t.Context()
			id, attemptID := f.pendingService(t)
			f.external.submitStatus = tc.status
			count, err := f.runner.DispatchBatch(ctx, 10)
			requireError(t, err, nil)
			if count != 1 {
				t.Fatal("expected one terminal runner result")
			}

			current, err := f.d.sessions.GetByID(ctx, id)
			requireError(t, err, nil)
			current, err = f.sessions.FinalizeSession(ctx, f.external.candidateIdentity, id, current.Version)
			requireError(t, err, nil)

			var errs [2]error
			var wg sync.WaitGroup
			for i := range 2 {
				wg.Go(func() {
					_, errs[i] = f.sessions.CalculateSessionScore(ctx, f.external.recruiter, id, current.Version)
				})
			}
			wg.Wait()
			if (errs[0] == nil) == (errs[1] == nil) {
				t.Fatalf("expected one score, got %v", errs)
			}
			for _, err := range errs {
				if err != nil {
					requireApplicationError(t, err, apperr.Aborted, "assessment_version_conflict")
				}
			}

			stored, err := f.d.sessions.GetByID(ctx, id)
			requireError(t, err, nil)
			if stored.Status != session.Evaluated || stored.Result == nil || uint32(stored.Result.Score()) != tc.want {
				t.Fatalf("stored session=%+v", stored)
			}
			if evidence := stored.Result.SubmissionIDs(); len(evidence) != 1 || evidence[0] != attemptID {
				t.Fatalf("unexpected score evidence %v", evidence)
			}

			var events int
			err = f.d.client.Executor(ctx).QueryRow(ctx,
				"SELECT count(*) FROM public.outbox_messages WHERE event_type='AssessmentCompleted'",
			).Scan(&events)
			requireError(t, err, nil)
			if events != 1 {
				t.Fatalf("completion events=%d", events)
			}
		})
	}
}
