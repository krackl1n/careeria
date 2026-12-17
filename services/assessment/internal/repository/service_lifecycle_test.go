package repository_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/score"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
	"github.com/krackl1n/careeria/services/assessment/internal/usecase/apperr"
)

func TestAssessmentServiceLifecycle(t *testing.T) {
	for _, tc := range []struct {
		name      string
		manual    bool
		wantScore uint32
	}{
		{name: "automatic", wantScore: 10000},
		{name: "live coding manual", manual: true, wantScore: 9000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newServices(t)
			ctx := t.Context()
			source := f.published(t, tc.manual)
			ext := f.external
			parent, err := f.templates.GetTemplate(ctx, ext.recruiter, source.TemplateID)
			requireError(t, err, nil)
			listed, err := f.templates.ListCompanyTemplates(ctx, ext.recruiter, ext.company, 10, nil)
			requireError(t, err, nil)
			if len(listed.Templates) != 1 {
				t.Fatal("template listing lost root")
			}
			loaded, err := f.templates.GetRevision(ctx, ext.recruiter, parent.ID, source.ID)
			requireError(t, err, nil)
			if loaded.ID != source.ID {
				t.Fatal("wrong revision")
			}
			revisions, err := f.templates.ListRevisions(ctx, ext.recruiter, parent.ID, 10, 0)
			requireError(t, err, nil)
			if len(revisions.Revisions) != 1 {
				t.Fatal("wrong revision summaries")
			}
			var reviewers []uuid.UUID
			if tc.manual {
				reviewers = ext.reviewers
			}
			requestID := uuid.New()
			current, err := f.sessions.AssignAssessment(ctx, ext.recruiter, source.ID, ext.candidateProfile, ext.application, requestID, reviewers, f.clock.value.Add(time.Hour))
			requireError(t, err, nil)
			assignedID := current.ID
			ext.invalidApplication = true
			replayed, err := f.sessions.AssignAssessment(ctx, ext.recruiter, source.ID, ext.candidateProfile, ext.application, requestID, reviewers, f.clock.value.Add(time.Hour))
			requireError(t, err, nil)
			ext.invalidApplication = false
			if replayed.ID != assignedID {
				t.Fatal("assignment replay created another session")
			}
			assigned, err := f.sessions.GetMyAssignedAssessments(ctx, ext.candidateIdentity, nil, 10, nil)
			requireError(t, err, nil)
			if len(assigned.Assessments) != 1 {
				t.Fatal("candidate ID was confused with identity ID")
			}
			details, err := f.sessions.GetSessionDetails(ctx, ext.candidateIdentity, current.ID)
			requireError(t, err, nil)
			if len(details.Tasks) != 0 {
				t.Fatal("scheduled session leaked tasks")
			}
			details, err = f.sessions.StartSession(ctx, ext.candidateIdentity, current.ID, current.Version)
			requireError(t, err, nil)
			current = details.Session
			if len(details.Tasks) != 1 || current.Status != session.InProgress {
				t.Fatal("session did not start")
			}
			if tc.manual {
				for _, actor := range []uuid.UUID{ext.candidateIdentity, ext.reviewers[0]} {
					access, err := f.sessions.InitializeLiveCoding(ctx, actor, current.ID)
					requireError(t, err, nil)
					if access.RoomName != current.ID.String() || access.ExpiresAt != current.ExpiresAt {
						t.Fatal("room not stable or token outlives session")
					}
				}
			} else {
				_, err := f.sessions.InitializeLiveCoding(ctx, ext.candidateIdentity, current.ID)
				requireApplicationError(t, err, apperr.FailedPrecondition, "")
			}
			before := current.Version
			submissionKey := uuid.New()
			attempt, version, err := f.sessions.SubmitTaskSolution(ctx, ext.candidateIdentity, current.ID, source.Tasks[0].ID(), submissionKey, before, "go", "secret-source-probe")
			requireError(t, err, nil)
			duplicate, duplicateVersion, err := f.sessions.SubmitTaskSolution(ctx, ext.candidateIdentity, current.ID, source.Tasks[0].ID(), submissionKey, before, "go", "secret-source-probe")
			requireError(t, err, nil)
			if duplicate.ID != attempt.ID || duplicateVersion != version {
				t.Fatal("submission replay changed shared guard")
			}
			current, err = f.sessions.FinalizeSession(ctx, ext.candidateIdentity, current.ID, version)
			requireError(t, err, nil)
			_, _, err = f.sessions.SubmitTaskSolution(ctx, ext.candidateIdentity, current.ID, source.Tasks[0].ID(), submissionKey, before, "go", "secret-source-probe")
			requireError(t, err, nil)
			count, err := f.runner.DispatchBatch(ctx, 10)
			requireError(t, err, nil)
			if count != 1 {
				t.Fatal("runner job not dispatched")
			}
			polled, err := f.sessions.PollSubmissionResult(ctx, ext.candidateIdentity, current.ID, attempt.ID)
			requireError(t, err, nil)
			if polled.Status != submission.Running {
				t.Fatalf("status=%s", polled.Status)
			}
			_, err = f.sessions.CalculateSessionScore(ctx, ext.recruiter, current.ID, current.Version)
			requireApplicationError(t, err, apperr.FailedPrecondition, "assessment_not_ready")
			count, _, err = f.runner.ReconcileBatch(ctx, 10, nil)
			requireError(t, err, nil)
			if count != 1 {
				t.Fatal("runner result not persisted")
			}
			var reviewKey uuid.UUID
			if tc.manual {
				_, err = f.sessions.CalculateSessionScore(ctx, ext.recruiter, current.ID, current.Version)
				requireApplicationError(t, err, apperr.FailedPrecondition, "assessment_not_ready")
				for i, reviewer := range reviewers {
					key := uuid.New()
					if i == 0 {
						reviewKey = key
					}
					rating := []grading.ReviewScore{{CriterionKey: "quality", Score: score.Percentage(8000 + i*2000)}}
					_, version, err := f.sessions.SubmitManualReview(ctx, reviewer, current.ID, key, current.Version, rating, "Review")
					requireError(t, err, nil)
					current.Version = version
					if i == 0 {
						_, err = f.sessions.CalculateSessionScore(ctx, ext.recruiter, current.ID, current.Version)
						requireApplicationError(t, err, apperr.FailedPrecondition, "assessment_not_ready")
					}
				}
			}
			current, err = f.sessions.CalculateSessionScore(ctx, ext.recruiter, current.ID, current.Version)
			requireError(t, err, nil)
			if current.Status != session.Evaluated || uint32(current.Result.Score()) != tc.wantScore {
				t.Fatalf("evaluation=%+v", current)
			}
			if tc.manual {
				_, version, err := f.sessions.SubmitManualReview(ctx, reviewers[0], current.ID, reviewKey, 1, []grading.ReviewScore{{CriterionKey: "quality", Score: 8000}}, "Review")
				requireError(t, err, nil)
				if version != current.Version {
					t.Fatal("review replay changed evaluated session")
				}
			}
			_, err = f.sessions.CalculateSessionScore(ctx, ext.recruiter, current.ID, current.Version)
			requireApplicationError(t, err, apperr.FailedPrecondition, "")
			report, err := f.sessions.GetAssessmentReport(ctx, ext.recruiter, current.ID, 10, nil)
			requireError(t, err, nil)
			raw, err := json.Marshal(report)
			requireError(t, err, nil)
			stored, err := f.d.submissions.GetByID(ctx, current.ID, attempt.ID)
			requireError(t, err, nil)
			for _, secret := range []string{"secret-source-probe", source.Tasks[0].TestSuiteFileID().String(), stored.RunnerOperationID.String()} {
				if strings.Contains(string(raw), secret) {
					t.Fatalf("report leaked %s", secret)
				}
			}
			if len(report.Submissions) != 1 || len(report.Reviews) != len(reviewers) {
				t.Fatal("report inputs incomplete")
			}
			count, _, err = f.runner.ReconcileBatch(ctx, 10, nil)
			requireError(t, err, nil)
			if count != 0 {
				t.Fatal("terminal result replay changed state")
			}
			var completed int
			err = f.d.client.Executor(ctx).QueryRow(ctx, "SELECT count(*) FROM public.outbox_messages WHERE event_type='TaskSubmissionCompleted'").Scan(&completed)
			requireError(t, err, nil)
			if completed != 1 {
				t.Fatalf("completion events=%d", completed)
			}
		})
	}
}
