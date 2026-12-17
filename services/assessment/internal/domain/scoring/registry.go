package scoring

import (
	"fmt"
	"strings"
	"time"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/assessmenttype"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/evaluation"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/review"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/revision"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
)

type Strategy interface {
	Kind() grading.Kind
	Version() string
	Calculate(*session.Session, *revision.Revision, []*submission.Submission, []*review.Review, time.Time) (evaluation.Result, error)
}

type strategyKey struct {
	kind    grading.Kind
	version string
}

type Registry struct {
	strategies map[strategyKey]Strategy
}

func NewRegistry(strategies ...Strategy) (*Registry, error) {
	r := &Registry{strategies: make(map[strategyKey]Strategy, len(strategies))}
	for _, strategy := range strategies {
		if strategy == nil || !strategy.Kind().Valid() || strings.TrimSpace(strategy.Version()) == "" {
			return nil, fmt.Errorf("%w: a scoring strategy needs kind and version", domain.ErrInvalid)
		}
		key := strategyKey{kind: strategy.Kind(), version: strategy.Version()}
		if _, ok := r.strategies[key]; ok {
			return nil, fmt.Errorf("%w: duplicate scoring strategy %s/%s", domain.ErrAlreadyExists, key.kind, key.version)
		}
		r.strategies[key] = strategy
	}
	return r, nil
}

func (r *Registry) ValidatePolicy(kind assessmenttype.Type, policy grading.Policy) error {
	if err := policy.RequireReady(kind); err != nil {
		return err
	}
	if r == nil {
		return fmt.Errorf("%w: scoring registry is unavailable", domain.ErrUnsupportedAlgorithm)
	}
	if _, ok := r.strategies[strategyKey{kind: policy.Kind(), version: policy.AlgorithmVersion()}]; !ok {
		return fmt.Errorf("%w: %s/%s", domain.ErrUnsupportedAlgorithm, policy.Kind(), policy.AlgorithmVersion())
	}
	return nil
}

func (r *Registry) Calculate(current *session.Session, source *revision.Revision, attempts []*submission.Submission, reviews []*review.Review, now time.Time) (evaluation.Result, error) {
	if source == nil {
		return evaluation.Result{}, fmt.Errorf("%w: scoring revision is required", domain.ErrInvalid)
	}
	policy := source.Configuration.ScoringPolicy
	if err := r.ValidatePolicy(source.Configuration.AssessmentType, policy); err != nil {
		return evaluation.Result{}, fmt.Errorf("resolve scoring strategy: %w", err)
	}
	strategy := r.strategies[strategyKey{kind: policy.Kind(), version: policy.AlgorithmVersion()}]
	return strategy.Calculate(current, source, attempts, reviews, now)
}
