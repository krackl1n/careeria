package grading_test

import (
	"errors"
	"testing"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/assessmenttype"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/score"
)

func TestNewWeighted(t *testing.T) {
	for _, tc := range []struct {
		name         string
		auto, manual score.Percentage
		criteria     []grading.Criterion
		want         error
	}{
		{name: "valid", auto: 6000, manual: 4000, criteria: []grading.Criterion{{Key: "quality", Title: "Quality", Weight: 10000}}},
		{name: "incomplete draft rubric", auto: 6000, manual: 4000},
		{name: "weights not full", auto: 6000, manual: 3000, want: domain.ErrInvalid},
		{name: "out of range", auto: 10001, want: domain.ErrInvalid},
		{name: "duplicate criterion", manual: 10000, criteria: []grading.Criterion{{Key: "quality", Title: "Quality", Weight: 5000}, {Key: "quality", Title: "Other", Weight: 5000}}, want: domain.ErrInvalid},
		{name: "rubric with zero manual weight", auto: 10000, criteria: []grading.Criterion{{Key: "quality", Title: "Quality", Weight: 10000}}, want: domain.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := grading.NewWeighted("v1", tc.auto, tc.manual, tc.criteria)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v want=%v", err, tc.want)
			}
			if err == nil && len(tc.criteria) > 0 {
				tc.criteria[0].Key = "changed"
				exposed := got.Criteria()
				if exposed[0].Key != "quality" {
					t.Fatal("policy aliases constructor input")
				}
				exposed[0].Key = "changed"
				if got.Criteria()[0].Key != "quality" {
					t.Fatal("policy exposes internal criteria")
				}
			}
		})
	}
}

func TestNewStrictAuto(t *testing.T) {
	for _, tc := range []struct {
		name, version string
		want          error
	}{{name: "v1", version: "v1"}, {name: "future version can be represented", version: "v2"}, {name: "empty", want: domain.ErrInvalid}, {name: "invalid", version: "v 1", want: domain.ErrInvalid}} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := grading.NewStrictAuto(tc.version)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error=%v", err)
			}
			if err == nil && (p.AutomaticWeight() != score.Full || p.ManualWeight() != 0 || p.Kind() != grading.StrictAuto) {
				t.Fatal("invalid strict policy")
			}
		})
	}
}

func TestPolicyRequireReady(t *testing.T) {
	for _, tc := range []struct {
		name   string
		kind   assessmenttype.Type
		weight score.Percentage
		want   error
	}{
		{name: "complete live rubric", kind: assessmenttype.LiveCoding, weight: 10000}, {name: "partial draft rubric", kind: assessmenttype.LiveCoding, weight: 5000, want: domain.ErrNotReady},
		{name: "wrong assessment type", kind: assessmenttype.PracticalCode, weight: 10000, want: domain.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := grading.NewLiveCodingRubric("v1", []grading.Criterion{{Key: "quality", Title: "Quality", Weight: tc.weight}})
			if err != nil {
				t.Fatal(err)
			}
			if err = p.RequireReady(tc.kind); !errors.Is(err, tc.want) {
				t.Fatalf("error=%v", err)
			}
		})
	}
}

func TestPolicyReviewNumerator(t *testing.T) {
	for _, tc := range []struct {
		name   string
		scores []grading.ReviewScore
		want   uint64
		err    error
	}{
		{name: "exact weighted numerator", scores: []grading.ReviewScore{{CriterionKey: "design", Score: 10000}, {CriterionKey: "quality", Score: 5000}}, want: 62500000},
		{name: "missing", scores: []grading.ReviewScore{{CriterionKey: "design", Score: 10000}}, err: domain.ErrInvalid},
		{name: "duplicate", scores: []grading.ReviewScore{{CriterionKey: "design", Score: 1}, {CriterionKey: "design", Score: 1}}, err: domain.ErrInvalid},
		{name: "unknown", scores: []grading.ReviewScore{{CriterionKey: "design", Score: 1}, {CriterionKey: "other", Score: 1}}, err: domain.ErrInvalid},
		{name: "outside range", scores: []grading.ReviewScore{{CriterionKey: "design", Score: 10001}, {CriterionKey: "quality", Score: 1}}, err: domain.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := grading.NewLiveCodingRubric("v1", []grading.Criterion{{Key: "quality", Title: "Quality", Weight: 7500}, {Key: "design", Title: "Design", Weight: 2500}})
			if err != nil {
				t.Fatal(err)
			}
			got, err := p.ReviewNumerator(tc.scores)
			if !errors.Is(err, tc.err) || got != tc.want {
				t.Fatalf("numerator=%d error=%v want=%d %v", got, err, tc.want, tc.err)
			}
		})
	}
}
