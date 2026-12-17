package testutil

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/assessmenttype"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/score"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/scoring"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/task"
)

var Now = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

func Registry(t testing.TB) *scoring.Registry {
	t.Helper()
	r, err := scoring.NewRegistry(scoring.StrictAutoV1{}, scoring.WeightedV1{}, scoring.LiveCodingRubricV1{})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func StrictPolicy(t testing.TB) grading.Policy {
	t.Helper()
	p, err := grading.NewStrictAuto("v1")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func Rubric(t testing.TB) grading.Policy {
	t.Helper()
	p, err := grading.NewLiveCodingRubric("v1", []grading.Criterion{{Key: "correctness", Title: "Correctness", Weight: score.Full}})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func Published(t testing.TB, policy grading.Policy, kind assessmenttype.Type, count int) *revision.Revision {
	t.Helper()
	config := revision.Configuration{
		AssessmentType:      kind,
		ScoringPolicy:       policy,
		TimeLimit:           10 * time.Minute,
		PassingThreshold:    7000,
		HasPassingThreshold: true,
	}
	source, err := revision.New(uuid.New(), uuid.New(), 1, config, Now)
	if err != nil {
		t.Fatal(err)
	}
	items := make([]task.Task, 0, count)
	for i := 0; i < count; i++ {
		item, err := task.New(uuid.New(), source.ID, "Task", "Implement a solution", uuid.New(), 10000, uint32(i), []string{"go"})
		if err != nil {
			t.Fatal(err)
		}
		items = append(items, item)
	}
	if err := source.ReplaceDraft(config, items, Now); err != nil {
		t.Fatal(err)
	}
	if err := source.Publish(Registry(t), []string{"go"}, Now); err != nil {
		t.Fatal(err)
	}
	return source
}

func Started(t testing.TB, source *revision.Revision, reviewers []uuid.UUID) *session.Session {
	t.Helper()
	current, err := session.Assign(uuid.New(), source, uuid.New(), uuid.New(), reviewers, Now.Add(time.Hour), Now)
	if err != nil {
		t.Fatal(err)
	}
	if err := current.Start(source, Now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	return current
}

func Attempt(t testing.TB, current *session.Session, source *revision.Revision, taskIndex int, created time.Time, status submission.Status) *submission.Submission {
	t.Helper()
	attempt, err := submission.New(uuid.New(), uuid.New(), current, source, source.Tasks[taskIndex].ID(), "go", "package main", created)
	if err != nil {
		t.Fatal(err)
	}
	if err := current.RecordSubmission(created); err != nil {
		t.Fatal(err)
	}
	if status == submission.Running {
		err = attempt.MarkRunning(attempt.RunnerOperationID, created)
	}
	if status.Terminal() {
		err = attempt.Complete(attempt.RunnerOperationID, status, submission.Metrics{}, created)
	}
	if err != nil {
		t.Fatal(err)
	}
	return attempt
}
