package repository_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/runnerjob"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func (f *services) pendingService(t *testing.T) (uuid.UUID, uuid.UUID) {
	t.Helper()
	source := f.published(t, false)
	ext := f.external
	assigned, err := f.sessions.AssignAssessment(t.Context(), ext.recruiter, source.ID, ext.candidateProfile, ext.application, uuid.New(), nil, f.clock.value.Add(time.Hour))
	requireError(t, err, nil)
	started, err := f.sessions.StartSession(t.Context(), ext.candidateIdentity, assigned.ID, assigned.Version)
	requireError(t, err, nil)
	attempt, _, err := f.sessions.SubmitTaskSolution(t.Context(), ext.candidateIdentity, assigned.ID, source.Tasks[0].ID(), uuid.New(), started.Session.Version, "go", "code")
	requireError(t, err, nil)
	return assigned.ID, attempt.ID
}

func TestRunnerDispatchBatchService(t *testing.T) {
	for _, tc := range []struct {
		name                    string
		network, wrongOperation bool
	}{
		{name: "unavailable runner", network: true},
		{name: "wrong operation result", wrongOperation: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newServices(t)
			_, attemptID := f.pendingService(t)
			f.external.wrongOperation = tc.wrongOperation
			if tc.network {
				f.external.runnerError = errors.New("private runner connection error")
			}
			for i := 1; i <= 3; i++ {
				count, err := f.runner.DispatchBatch(t.Context(), 10)
				requireError(t, err, nil)
				if count != 1 {
					t.Fatal("claimed job missing")
				}
			}
			job, err := f.d.jobs.GetByID(t.Context(), attemptID)
			requireError(t, err, nil)
			if job.Status != runnerjob.Failed || job.Attempts != 3 || job.LeaseToken != uuid.Nil {
				t.Fatalf("job=%+v", job)
			}
			code := "RUNNER_UNAVAILABLE"
			if tc.wrongOperation {
				code = "RUNNER_PROTOCOL_ERROR"
			}
			if job.LastErrorCode != code {
				t.Fatalf("error code=%s", job.LastErrorCode)
			}
			attempt, err := f.d.submissions.GetByOperation(t.Context(), job.RunnerOperationID)
			requireError(t, err, nil)
			if attempt.Status != submission.Pending {
				t.Fatal("runner failure fabricated a code result")
			}
			count, err := f.runner.DispatchBatch(t.Context(), 10)
			requireError(t, err, nil)
			if count != 0 {
				t.Fatal("exhausted job was redispatched")
			}
		})
	}
}

func TestRunnerRecoverExpiredService(t *testing.T) {
	for _, name := range []string{"expired worker cannot persist acknowledgement and retry keeps operation"} {
		t.Run(name, func(t *testing.T) {
			f := newServices(t)
			_, attemptID := f.pendingService(t)
			f.external.onSubmit = func() { f.clock.value = f.clock.value.Add(2 * time.Minute) }
			count, err := f.runner.DispatchBatch(t.Context(), 10)
			requireError(t, err, nil)
			if count != 0 {
				t.Fatal("expired lease persisted runner acknowledgement")
			}
			job, err := f.d.jobs.GetByID(t.Context(), attemptID)
			requireError(t, err, nil)
			if job.Status != runnerjob.Dispatching {
				t.Fatal("expired lease unexpectedly completed")
			}
			operation := job.RunnerOperationID
			count, err = f.runner.RecoverExpired(t.Context(), 10)
			requireError(t, err, nil)
			if count != 1 {
				t.Fatal("lease not recovered")
			}
			f.external.onSubmit = nil
			count, err = f.runner.DispatchBatch(t.Context(), 10)
			requireError(t, err, nil)
			if count != 1 {
				t.Fatal("recovered job not dispatched")
			}
			job, err = f.d.jobs.GetByID(t.Context(), attemptID)
			requireError(t, err, nil)
			if job.Status != runnerjob.Dispatched || job.RunnerOperationID != operation || job.Attempts != 2 {
				t.Fatalf("recovered=%+v", job)
			}
		})
	}
}

func TestRunnerReconcileBatchService(t *testing.T) {
	for _, tc := range []struct {
		name                              string
		late, wrongOperation, unavailable bool
	}{
		{name: "late result preserves expired session", late: true},
		{name: "wrong operation ignored", wrongOperation: true},
		{name: "unavailable result", unavailable: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newServices(t)
			sessionID, attemptID := f.pendingService(t)
			_, err := f.runner.DispatchBatch(t.Context(), 10)
			requireError(t, err, nil)
			if tc.late {
				past := f.clock.value.Add(-20 * time.Minute)
				_, err = f.d.client.Executor(t.Context()).Exec(t.Context(), "UPDATE public.assessment_sessions SET created_at=$2,updated_at=$2,started_at=$2,expires_at=$3 WHERE id=$1", sessionID, past, past.Add(10*time.Minute))
				requireError(t, err, nil)
				count, err := f.expiry.RunBatch(t.Context(), 10)
				requireError(t, err, nil)
				if count != 1 {
					t.Fatal("session not expired")
				}
			}
			f.external.wrongOperation = tc.wrongOperation
			if tc.unavailable {
				f.external.runnerError = errors.New("runner unavailable")
			}
			count, _, err := f.runner.ReconcileBatch(t.Context(), 10, nil)
			if tc.wrongOperation {
				requireApplicationError(t, err, apperr.Unavailable, "assessment_runner_protocol_error")
			} else if tc.unavailable {
				requireApplicationError(t, err, apperr.Unavailable, "assessment_dependency_unavailable")
			} else {
				requireError(t, err, nil)
			}
			attempt, err := f.d.submissions.GetByID(t.Context(), sessionID, attemptID)
			requireError(t, err, nil)
			if tc.late {
				if count != 1 || attempt.Status != submission.Passed {
					t.Fatal("late result not recorded")
				}
				current, err := f.d.sessions.GetByID(t.Context(), sessionID)
				requireError(t, err, nil)
				if current.Status != session.Expired || current.Result != nil {
					t.Fatal("late runner result resurrected session")
				}
			} else if count != 0 || attempt.Status != submission.Running {
				t.Fatal("untrusted result changed attempt")
			}
		})
	}
}

func TestSessionExpiryService(t *testing.T) {
	for _, name := range []string{"expiry persists aggregate and one event per session"} {
		t.Run(name, func(t *testing.T) {
			f := newServices(t)
			f.clock.value = f.clock.value.Add(-2 * time.Hour)
			source := f.published(t, false)
			for range 3 {
				_, err := f.sessions.AssignAssessment(t.Context(), f.external.recruiter, source.ID, f.external.candidateProfile, f.external.application, uuid.New(), nil, f.clock.value.Add(time.Hour))
				requireError(t, err, nil)
			}
			f.clock.value = f.d.now
			count, err := f.expiry.RunBatch(t.Context(), 10)
			requireError(t, err, nil)
			if count != 3 {
				t.Fatalf("expired=%d", count)
			}
			count, err = f.expiry.RunBatch(t.Context(), 10)
			requireError(t, err, nil)
			if count != 0 {
				t.Fatal("expiry replay changed state")
			}
			var events int
			err = f.d.client.Executor(t.Context()).QueryRow(t.Context(), "SELECT count(*) FROM public.outbox_messages WHERE event_type='AssessmentExpired'").Scan(&events)
			requireError(t, err, nil)
			if events != 3 {
				t.Fatalf("events=%d", events)
			}
		})
	}
}

func TestRunnerReconcileBatchPersistence(t *testing.T) {
	for _, tc := range []struct {
		name            string
		invalidResult   bool
		encodingFailure bool
		unchanged       bool
		wantChanges     int
	}{
		{name: "both completions", wantChanges: 2},
		{name: "one bad response does not discard the other", invalidResult: true, wantChanges: 1},
		{name: "outbox failure rolls back both attempts", encodingFailure: true},
		{name: "unchanged results require no events", unchanged: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newServices(t)
			ctx := t.Context()
			_, firstID := f.pendingService(t)
			_, secondID := f.pendingService(t)
			count, err := f.runner.DispatchBatch(ctx, 10)
			requireError(t, err, nil)
			if count != 2 {
				t.Fatalf("dispatched %d jobs", count)
			}

			if tc.invalidResult {
				job, err := f.d.jobs.GetByID(ctx, firstID)
				requireError(t, err, nil)
				f.external.invalidPollOperation = job.RunnerOperationID
			}
			if tc.encodingFailure {
				f.encoder = failedEventEncoder{}
				f.build(t)
			}
			if tc.unchanged {
				f.external.pollStatus = submission.Running
			}

			count, _, err = f.runner.ReconcileBatch(ctx, 10, nil)
			switch {
			case tc.encodingFailure:
				requireApplicationError(t, err, apperr.Internal, "assessment_event_encoding_failed")
			case tc.invalidResult:
				requireApplicationError(t, err, apperr.Unavailable, "assessment_runner_protocol_error")
			default:
				requireError(t, err, nil)
			}
			if count != tc.wantChanges || f.external.pollCalls != 2 {
				t.Fatalf("changes=%d polls=%d", count, f.external.pollCalls)
			}

			const query = `
SELECT
    (SELECT status FROM public.task_submissions WHERE id=$1),
    (SELECT status FROM public.task_submissions WHERE id=$2),
    (SELECT count(*) FROM public.outbox_messages WHERE event_type='TaskSubmissionCompleted')
`
			var first, second submission.Status
			var events int
			err = f.d.client.Executor(ctx).QueryRow(ctx, query, firstID, secondID).Scan(&first, &second, &events)
			requireError(t, err, nil)

			wantFirst, wantSecond := submission.Running, submission.Running
			if tc.wantChanges == 2 {
				wantFirst = submission.Passed
			}
			if tc.wantChanges >= 1 {
				wantSecond = submission.Passed
			}
			if first != wantFirst || second != wantSecond || events != tc.wantChanges {
				t.Fatalf("statuses=%s, %s; events=%d", first, second, events)
			}
		})
	}
}
