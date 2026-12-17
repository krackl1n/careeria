package scoring_test

import (
	"errors"
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/assessmenttype"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/review"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/score"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/scoring"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/task"
	"github.com/krackl1n/careeria/services/assessment/internal/testutil"
)

func TestStrictAutoV1Calculate(t *testing.T) {
	for _, tc := range []struct {
		name     string
		statuses []submission.Status
		want     score.Percentage
		passed   bool
		err      error
	}{
		{name: "all passed", statuses: []submission.Status{submission.Passed, submission.Passed}, want: 10000, passed: true},
		{name: "missing task", statuses: []submission.Status{submission.Passed}},
		{name: "failed", statuses: []submission.Status{submission.Passed, submission.Failed}},
		{name: "compilation error", statuses: []submission.Status{submission.Passed, submission.CompilationError}},
		{name: "timeout", statuses: []submission.Status{submission.Passed, submission.Timeout}},
		{name: "pending blocks", statuses: []submission.Status{submission.Passed, submission.Pending}, err: domain.ErrNotReady},
		{name: "running blocks", statuses: []submission.Status{submission.Passed, submission.Running}, err: domain.ErrNotReady},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := testutil.Published(t, testutil.StrictPolicy(t), assessmenttype.PracticalCode, 2)
			source.Configuration.PassingThreshold = 0
			current := testutil.Started(t, source, nil)
			var attempts []*submission.Submission
			for i, status := range tc.statuses {
				attempts = append(attempts, testutil.Attempt(t, current, source, i, testutil.Now.Add(2*time.Minute), status))
			}
			now := testutil.Now.Add(3 * time.Minute)
			if err := current.Finalize(now); err != nil {
				t.Fatal(err)
			}
			before := *current
			result, err := (scoring.StrictAutoV1{}).Calculate(current, source, attempts, nil, now)
			if !errors.Is(err, tc.err) {
				t.Fatalf("error=%v want=%v", err, tc.err)
			}
			if err == nil && (result.Score() != tc.want || result.Passed() != tc.passed || result.SessionVersion() != current.Version) {
				t.Fatalf("score=%d passed=%t version=%d", result.Score(), result.Passed(), result.SessionVersion())
			}
			if !reflect.DeepEqual(before, *current) {
				t.Fatal("pure calculation changed session")
			}
		})
	}
}

func TestRegistryCalculate(t *testing.T) {
	for _, tc := range []struct {
		name                              string
		old, new                          submission.Status
		tied, reverse, foreign, duplicate bool
		want                              score.Percentage
		err                               error
	}{
		{name: "latest pass ignores older pending", old: submission.Pending, new: submission.Passed, want: 10000},
		{name: "latest pending blocks older pass", old: submission.Passed, new: submission.Pending, err: domain.ErrNotReady},
		{name: "latest failure does not fall back", old: submission.Passed, new: submission.Failed},
		{name: "input order does not select attempt", old: submission.Passed, new: submission.Failed, reverse: true},
		{name: "UUID resolves timestamp tie", old: submission.Passed, new: submission.Failed, tied: true, reverse: true},
		{name: "foreign session", old: submission.Passed, new: submission.Passed, foreign: true, err: domain.ErrScope},
		{name: "duplicate evidence", old: submission.Passed, new: submission.Passed, duplicate: true, err: domain.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := testutil.Published(t, testutil.StrictPolicy(t), assessmenttype.PracticalCode, 1)
			current := testutil.Started(t, source, nil)
			first := testutil.Attempt(t, current, source, 0, testutil.Now.Add(2*time.Minute), tc.old)
			created := testutil.Now.Add(3 * time.Minute)
			if tc.tied {
				created = first.CreatedAt
			}
			second := testutil.Attempt(t, current, source, 0, created, tc.new)
			if tc.tied {
				first.ID = uuid.MustParse("00000000-0000-0000-0000-000000000001")
				second.ID = uuid.MustParse("00000000-0000-0000-0000-000000000002")
			}
			attempts := []*submission.Submission{first, second}
			if tc.reverse {
				attempts[0], attempts[1] = attempts[1], attempts[0]
			}
			if tc.foreign {
				second.SessionID = uuid.New()
			}
			if tc.duplicate {
				attempts = append(attempts, second)
			}
			now := testutil.Now.Add(4 * time.Minute)
			if err := current.Finalize(now); err != nil {
				t.Fatal(err)
			}
			result, err := testutil.Registry(t).Calculate(current, source, attempts, nil, now)
			if !errors.Is(err, tc.err) {
				t.Fatalf("error=%v want=%v", err, tc.err)
			}
			if err == nil {
				ids := result.SubmissionIDs()
				if result.Score() != tc.want || len(ids) != 1 || ids[0] != second.ID {
					t.Fatalf("score=%d evidence=%v", result.Score(), ids)
				}
			}
		})
	}
}

func weighted(t *testing.T, auto, manual score.Percentage) grading.Policy {
	t.Helper()
	var criteria []grading.Criterion
	if manual > 0 {
		criteria = []grading.Criterion{{Key: "correctness", Title: "Correctness", Weight: 10000}}
	}
	policy, err := grading.NewWeighted("v1", auto, manual, criteria)
	if err != nil {
		t.Fatal(err)
	}
	return policy
}

func publishedWithScores(t *testing.T, policy grading.Policy, maxima []uint64) *revision.Revision {
	t.Helper()
	config := revision.Configuration{AssessmentType: assessmenttype.PracticalCode, ScoringPolicy: policy, TimeLimit: 10 * time.Minute, PassingThreshold: 7000, HasPassingThreshold: true}
	source, err := revision.New(uuid.New(), uuid.New(), 1, config, testutil.Now)
	if err != nil {
		t.Fatal(err)
	}
	items := make([]task.Task, len(maxima))
	for i, maximum := range maxima {
		items[i], err = task.New(uuid.New(), source.ID, "Task", "Solve", uuid.New(), maximum, uint32(i), []string{"go"})
		if err != nil {
			t.Fatal(err)
		}
	}
	if err = source.ReplaceDraft(config, items, testutil.Now); err != nil {
		t.Fatal(err)
	}
	if err = source.Publish(testutil.Registry(t), []string{"go"}, testutil.Now); err != nil {
		t.Fatal(err)
	}
	return source
}

func TestWeightedV1Calculate(t *testing.T) {
	for _, tc := range []struct {
		name         string
		maxima       []uint64
		statuses     []submission.Status
		auto, manual score.Percentage
		ratings      []score.Percentage
		want         score.Percentage
	}{
		{name: "task weights", maxima: []uint64{1, 3}, statuses: []submission.Status{submission.Passed, submission.Failed}, auto: 10000, want: 2500},
		{name: "missing task zero", maxima: []uint64{1, 2}, statuses: []submission.Status{submission.Passed}, auto: 10000, want: 3333},
		{name: "round up", maxima: []uint64{2, 1}, statuses: []submission.Status{submission.Passed}, auto: 10000, want: 6667},
		{name: "sum beyond uint64", maxima: []uint64{math.MaxUint64, math.MaxUint64}, statuses: []submission.Status{submission.Passed}, auto: 10000, want: 5000},
		{name: "automatic and reviewer mean", maxima: []uint64{1, 1}, statuses: []submission.Status{submission.Passed, submission.Failed}, auto: 6000, manual: 4000, ratings: []score.Percentage{8000, 10000}, want: 6600},
		{name: "round only final result", maxima: []uint64{1, 2}, statuses: []submission.Status{submission.Passed}, auto: 5000, manual: 5000, ratings: []score.Percentage{3334}, want: 3334},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := publishedWithScores(t, weighted(t, tc.auto, tc.manual), tc.maxima)
			reviewers := make([]uuid.UUID, len(tc.ratings))
			for i := range reviewers {
				reviewers[i] = uuid.New()
			}
			current := testutil.Started(t, source, reviewers)
			var attempts []*submission.Submission
			for i, status := range tc.statuses {
				attempts = append(attempts, testutil.Attempt(t, current, source, i, testutil.Now.Add(2*time.Minute), status))
			}
			now := testutil.Now.Add(3 * time.Minute)
			if err := current.Finalize(now); err != nil {
				t.Fatal(err)
			}
			var reviews []*review.Review
			for i, rating := range tc.ratings {
				item, err := review.New(uuid.New(), current, source, reviewers[i], []grading.ReviewScore{{CriterionKey: "correctness", Score: rating}}, "", now)
				if err != nil {
					t.Fatal(err)
				}
				reviews = append(reviews, item)
				if err := current.RecordReview(reviewers[i], now); err != nil {
					t.Fatal(err)
				}
			}
			result, err := (scoring.WeightedV1{}).Calculate(current, source, attempts, reviews, now)
			if err != nil {
				t.Fatal(err)
			}
			if result.Score() != tc.want || result.Passed() != (tc.want >= 7000) {
				t.Fatalf("score=%d passed=%t want=%d", result.Score(), result.Passed(), tc.want)
			}
			if err := current.ApplyEvaluation(source, result, now); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestLiveCodingRubricV1Calculate(t *testing.T) {
	for _, tc := range []struct {
		name                                   string
		ratings                                []score.Percentage
		duplicate, foreign, boolBeforeFinalize bool
		want                                   score.Percentage
		err                                    error
	}{
		{name: "mean of all reviewers", ratings: []score.Percentage{6000, 9000}, want: 7500},
		{name: "half up", ratings: []score.Percentage{0, 1}, want: 1},
		{name: "wait for every reviewer", ratings: []score.Percentage{6000}, err: domain.ErrNotReady},
		{name: "duplicate reviewer", ratings: []score.Percentage{6000, 9000}, duplicate: true, err: domain.ErrAlreadyExists},
		{name: "foreign session", ratings: []score.Percentage{6000, 9000}, foreign: true, err: domain.ErrScope},
		{name: "review evidence before submit", ratings: []score.Percentage{6000, 9000}, boolBeforeFinalize: true, err: domain.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := testutil.Published(t, testutil.Rubric(t), assessmenttype.LiveCoding, 1)
			reviewers := []uuid.UUID{uuid.New(), uuid.New()}
			current := testutil.Started(t, source, reviewers)
			now := testutil.Now.Add(3 * time.Minute)
			if err := current.Finalize(now); err != nil {
				t.Fatal(err)
			}
			var reviews []*review.Review
			for i, rating := range tc.ratings {
				who := reviewers[i]
				if tc.duplicate {
					who = reviewers[0]
				}
				item, err := review.New(uuid.New(), current, source, who, []grading.ReviewScore{{CriterionKey: "correctness", Score: rating}}, "", now)
				if err != nil {
					t.Fatal(err)
				}
				reviews = append(reviews, item)
			}
			if tc.foreign {
				reviews[0].SessionID = uuid.New()
			}
			if tc.boolBeforeFinalize {
				reviews[0].CreatedAt = current.SubmittedAt.Add(-time.Second)
			}
			result, err := (scoring.LiveCodingRubricV1{}).Calculate(current, source, nil, reviews, now)
			if !errors.Is(err, tc.err) {
				t.Fatalf("error=%v want=%v", err, tc.err)
			}
			if err == nil && (result.Score() != tc.want || len(result.ReviewIDs()) != 2) {
				t.Fatalf("score=%d reviews=%v", result.Score(), result.ReviewIDs())
			}
		})
	}
}

func TestNewRegistry(t *testing.T) {
	for _, tc := range []struct {
		name       string
		strategies []scoring.Strategy
		want       error
	}{
		{name: "builtins", strategies: []scoring.Strategy{scoring.StrictAutoV1{}, scoring.WeightedV1{}, scoring.LiveCodingRubricV1{}}},
		{name: "nil", strategies: []scoring.Strategy{nil}, want: domain.ErrInvalid},
		{name: "duplicate", strategies: []scoring.Strategy{scoring.StrictAutoV1{}, scoring.StrictAutoV1{}}, want: domain.ErrAlreadyExists},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := scoring.NewRegistry(tc.strategies...)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v", err)
			}
		})
	}
}

func TestRegistryValidatePolicy(t *testing.T) {
	for _, tc := range []struct {
		version string
		want    error
	}{{version: "v1"}, {version: "v2", want: domain.ErrUnsupportedAlgorithm}} {
		t.Run(tc.version, func(t *testing.T) {
			policy, err := grading.NewStrictAuto(tc.version)
			if err != nil {
				t.Fatal(err)
			}
			if err = testutil.Registry(t).ValidatePolicy(assessmenttype.PracticalCode, policy); !errors.Is(err, tc.want) {
				t.Fatalf("error=%v", err)
			}
		})
	}
}
