package session_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/assessmenttype"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/evaluation"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
	"github.com/krackl1n/careeria/services/assessment/internal/testutil"
)

func TestAssign(t *testing.T) {
	for _, tc := range []struct {
		name                                        string
		manual, noReview, duplicate, draft, expired bool
		want                                        error
	}{
		{name: "automatic"}, {name: "manual", manual: true}, {name: "manual without reviewer", manual: true, noReview: true, want: domain.ErrNotReady},
		{name: "duplicate reviewers", duplicate: true, want: domain.ErrInvalid}, {name: "draft", draft: true, want: domain.ErrNotPublished}, {name: "deadline equality", expired: true, want: domain.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			policy, kind := testutil.StrictPolicy(t), assessmenttype.PracticalCode
			if tc.manual {
				policy, kind = testutil.Rubric(t), assessmenttype.LiveCoding
			}
			source := testutil.Published(t, policy, kind, 1)
			reviewers := []uuid.UUID{uuid.New()}
			if tc.noReview {
				reviewers = nil
			}
			if tc.duplicate {
				reviewers = append(reviewers, reviewers[0])
			}
			if tc.draft {
				source.Status = "DRAFT"
			}
			until := testutil.Now.Add(time.Hour)
			if tc.expired {
				until = testutil.Now
			}
			got, err := session.Assign(uuid.New(), source, uuid.New(), uuid.New(), reviewers, until, testutil.Now)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v want=%v", err, tc.want)
			}
			if err == nil {
				if got.Version != 1 || got.Status != session.Scheduled {
					t.Fatalf("assignment=%+v", got)
				}
				reviewers[0] = uuid.Nil
				if got.ReviewerIdentityIDs[0] == uuid.Nil {
					t.Fatal("reviewers alias input")
				}
			}
		})
	}
}

func TestStart(t *testing.T) {
	for _, tc := range []struct {
		name    string
		at      time.Duration
		started bool
		want    error
	}{
		{name: "before deadline", at: 59 * time.Minute}, {name: "exact deadline", at: time.Hour, want: domain.ErrExpired}, {name: "after deadline", at: 2 * time.Hour, want: domain.ErrExpired}, {name: "twice", at: time.Minute, started: true, want: domain.ErrState},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := testutil.Published(t, testutil.StrictPolicy(t), assessmenttype.PracticalCode, 1)
			current, err := session.Assign(uuid.New(), source, uuid.New(), uuid.New(), nil, testutil.Now.Add(time.Hour), testutil.Now)
			if err != nil {
				t.Fatal(err)
			}
			if tc.started {
				if err := current.Start(source, testutil.Now); err != nil {
					t.Fatal(err)
				}
			}
			before := *current
			now := testutil.Now.Add(tc.at)
			err = current.Start(source, now)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v want=%v", err, tc.want)
			}
			if err != nil {
				if !reflect.DeepEqual(before, *current) {
					t.Fatal("failed start mutated session")
				}
				return
			}
			if current.ExpiresAt != now.Add(10*time.Minute) || current.StartedAt != now || current.Version != 2 {
				t.Fatalf("execution interval=%+v", current)
			}
		})
	}
}

func TestRecordSubmission(t *testing.T) {
	for _, tc := range []struct {
		name     string
		at       time.Duration
		finalize bool
		want     error
	}{
		{name: "active", at: 2 * time.Minute}, {name: "deadline", at: 11 * time.Minute, want: domain.ErrExpired}, {name: "finalized", at: 3 * time.Minute, finalize: true, want: domain.ErrState},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := testutil.Published(t, testutil.StrictPolicy(t), assessmenttype.PracticalCode, 1)
			current := testutil.Started(t, source, nil)
			if tc.finalize {
				if err := current.Finalize(testutil.Now.Add(2 * time.Minute)); err != nil {
					t.Fatal(err)
				}
			}
			before := *current
			err := current.RecordSubmission(testutil.Now.Add(tc.at))
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v want=%v", err, tc.want)
			}
			if err == nil && current.Version != before.Version+1 {
				t.Fatal("submission did not advance CAS guard")
			}
			if err != nil && !reflect.DeepEqual(before, *current) {
				t.Fatal("failure mutated session")
			}
		})
	}
}

func TestFinalize(t *testing.T) {
	for _, tc := range []struct {
		name string
		at   time.Duration
		want error
	}{
		{name: "before deadline", at: 10 * time.Minute}, {name: "at deadline without worker", at: 11 * time.Minute, want: domain.ErrExpired},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := testutil.Published(t, testutil.StrictPolicy(t), assessmenttype.PracticalCode, 1)
			current := testutil.Started(t, source, nil)
			before := *current
			now := testutil.Now.Add(tc.at)
			err := current.Finalize(now)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v want=%v", err, tc.want)
			}
			if err == nil && (current.Status != session.Submitted || current.SubmittedAt != now || current.Version != before.Version+1) {
				t.Fatalf("finalized=%+v", current)
			}
			if err != nil && !reflect.DeepEqual(before, *current) {
				t.Fatal("failure mutated session")
			}
		})
	}
}

func TestExpire(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		scheduled, submitted bool
		at                   time.Duration
		want                 error
	}{
		{name: "running early", at: 10 * time.Minute, want: domain.ErrNotExpired}, {name: "running exact deadline", at: 11 * time.Minute},
		{name: "scheduled exact deadline", scheduled: true, at: time.Hour}, {name: "submitted survives", submitted: true, at: time.Hour, want: domain.ErrState},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := testutil.Published(t, testutil.StrictPolicy(t), assessmenttype.PracticalCode, 1)
			current := testutil.Started(t, source, nil)
			if tc.scheduled {
				current.Status = session.Scheduled
				current.StartedAt = time.Time{}
				current.ExpiresAt = time.Time{}
			}
			if tc.submitted {
				if err := current.Finalize(testutil.Now.Add(2 * time.Minute)); err != nil {
					t.Fatal(err)
				}
			}
			now := testutil.Now.Add(tc.at)
			err := current.Expire(now)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v want=%v", err, tc.want)
			}
			if err == nil {
				before := *current
				if err := current.Expire(now); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(before, *current) {
					t.Fatal("expiry replay changed state")
				}
				if err := current.RequireSubmissionWindow(now); !errors.Is(err, domain.ErrExpired) {
					t.Fatalf("expired window=%v", err)
				}
			}
		})
	}
}

func TestRecordReview(t *testing.T) {
	for _, tc := range []struct {
		name              string
		finalize, foreign bool
		want              error
	}{
		{name: "after submitted even after execution deadline", finalize: true}, {name: "before submit", want: domain.ErrState}, {name: "unassigned", finalize: true, foreign: true, want: domain.ErrReviewerNotAssigned},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := testutil.Published(t, testutil.Rubric(t), assessmenttype.LiveCoding, 1)
			reviewer := uuid.New()
			current := testutil.Started(t, source, []uuid.UUID{reviewer})
			if tc.finalize {
				if err := current.Finalize(testutil.Now.Add(2 * time.Minute)); err != nil {
					t.Fatal(err)
				}
			}
			if tc.foreign {
				reviewer = uuid.New()
			}
			version := current.Version
			err := current.RecordReview(reviewer, testutil.Now.Add(time.Hour))
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v want=%v", err, tc.want)
			}
			if err == nil && current.Version != version+1 {
				t.Fatal("review did not advance session guard")
			}
		})
	}
}

func TestRequireLiveCoding(t *testing.T) {
	for _, tc := range []struct {
		name string
		kind assessmenttype.Type
		want error
	}{
		{name: "live", kind: assessmenttype.LiveCoding}, {name: "practical", kind: assessmenttype.PracticalCode, want: domain.ErrState},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := testutil.Published(t, testutil.StrictPolicy(t), tc.kind, 1)
			current := testutil.Started(t, source, nil)
			if err := current.RequireLiveCoding(source, testutil.Now.Add(2*time.Minute)); !errors.Is(err, tc.want) {
				t.Fatalf("error=%v", err)
			}
		})
	}
}

func TestApplyEvaluation(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		stale, foreign, repeat bool
		want                   error
	}{
		{name: "apply"}, {name: "stale session version", stale: true, want: domain.ErrVersionConflict}, {name: "foreign result", foreign: true, want: domain.ErrScope}, {name: "no recalculation", repeat: true, want: domain.ErrImmutable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := testutil.Published(t, testutil.StrictPolicy(t), assessmenttype.PracticalCode, 1)
			current := testutil.Started(t, source, nil)
			now := testutil.Now.Add(2 * time.Minute)
			if err := current.Finalize(now); err != nil {
				t.Fatal(err)
			}
			id, version := current.ID, current.Version
			if tc.foreign {
				id = uuid.New()
			}
			if tc.stale {
				version--
			}
			result, err := evaluation.New(id, source.ID, version, 10000, true, "v1", nil, nil, now)
			if err != nil {
				t.Fatal(err)
			}
			if tc.repeat {
				if err := current.ApplyEvaluation(source, result, now); err != nil {
					t.Fatal(err)
				}
			}
			before := *current
			err = current.ApplyEvaluation(source, result, now)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v want=%v", err, tc.want)
			}
			if err == nil && (current.Status != session.Evaluated || current.Result == nil || current.Version != before.Version+1) {
				t.Fatalf("evaluated=%+v", current)
			}
			if err != nil && !reflect.DeepEqual(before, *current) {
				t.Fatal("failed evaluation changed session")
			}
		})
	}
}
