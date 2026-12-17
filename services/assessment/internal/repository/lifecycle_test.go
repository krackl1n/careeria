package repository_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/review"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/score"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
)

func TestAssessmentPersistenceLifecycle(t *testing.T) {
	for _, tc := range []struct {
		name   string
		manual bool
		want   score.Percentage
	}{{name: "automatic", want: 10000}, {name: "manual", manual: true, want: 8500}} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDatabase(t)
			ctx := t.Context()
			source := d.published(t, tc.manual)
			loaded, err := d.revisions.GetByID(ctx, source.ID)
			requireError(t, err, nil)
			if !reflect.DeepEqual(loaded, source) {
				t.Fatalf("revision roundtrip\ngot=%+v\nwant=%+v", loaded, source)
			}
			var reviewers []uuid.UUID
			if tc.manual {
				reviewers = []uuid.UUID{uuid.New(), uuid.New()}
			}
			current := d.started(t, source, reviewers)
			attempt := d.pending(t, current, source)
			execution := int64(0)
			memory := int64(123456)
			metrics, err := submission.NewMetrics(&execution, &memory)
			requireError(t, err, nil)
			requireError(t, d.tx.Do(ctx, func(ctx context.Context) error {
				before := attempt.Version
				if err := attempt.Complete(attempt.RunnerOperationID, submission.Passed, metrics, d.now); err != nil {
					return err
				}
				if err := d.submissions.Update(ctx, attempt, before); err != nil {
					return err
				}
				before = current.Version
				if err := current.Finalize(d.now); err != nil {
					return err
				}
				return d.sessions.Update(ctx, current, before)
			}), nil)
			if tc.manual {
				for i, identity := range reviewers {
					item, err := review.New(uuid.New(), current, source, identity, []grading.ReviewScore{{CriterionKey: "quality", Score: score.Percentage(8000 + i*1000)}}, "Feedback", d.now)
					requireError(t, err, nil)
					requireError(t, d.tx.Do(ctx, func(ctx context.Context) error {
						if err := d.reviews.Create(ctx, item, uuid.New(), "review-hash"); err != nil {
							return err
						}
						before := current.Version
						if err := current.RecordReview(identity, d.now); err != nil {
							return err
						}
						return d.sessions.Update(ctx, current, before)
					}), nil)
				}
			}
			latest, err := d.submissions.ListLatest(ctx, current.ID)
			requireError(t, err, nil)
			ratings, err := d.reviews.List(ctx, current.ID)
			requireError(t, err, nil)
			result, err := registry(t).Calculate(current, source, latest, ratings, d.now)
			requireError(t, err, nil)
			requireError(t, d.tx.Do(ctx, func(ctx context.Context) error {
				before := current.Version
				if err := current.ApplyEvaluation(source, result, d.now); err != nil {
					return err
				}
				if err := d.sessions.Update(ctx, current, before); err != nil {
					return err
				}
				return d.outbox.Create(ctx, uuid.New(), uuid.New(), current.ID, "AssessmentSession", "AssessmentCompleted", current.Version, []byte(`{"score":10000}`), d.now)
			}), nil)
			stored, err := d.sessions.GetByID(ctx, current.ID)
			requireError(t, err, nil)
			if stored.Status != session.Evaluated || stored.Result == nil || stored.Result.Score() != tc.want || !stored.Result.Passed() {
				t.Fatalf("stored evaluation=%+v", stored)
			}
			if !reflect.DeepEqual(result.SubmissionIDs(), stored.Result.SubmissionIDs()) || len(stored.Result.ReviewIDs()) != len(reviewers) {
				t.Fatal("evaluation evidence lost")
			}
			overview, err := d.views.GetOverview(ctx, current.ID)
			requireError(t, err, nil)
			if overview.Title != "Assessment" || overview.TemplateID != source.TemplateID {
				t.Fatalf("overview=%+v", overview)
			}
			page, err := d.views.ListAssigned(ctx, current.CandidateID, nil, 10, nil)
			requireError(t, err, nil)
			if len(page.Assessments) != 1 || page.Assessments[0].Session.Result.Score() != tc.want {
				t.Fatalf("assignments=%+v", page)
			}
			byOperation, err := d.submissions.GetByOperation(ctx, attempt.RunnerOperationID)
			requireError(t, err, nil)
			if byOperation.SourceCode != attempt.SourceCode || byOperation.Metrics != metrics {
				t.Fatal("submission source or nullable metrics lost")
			}
		})
	}
}
