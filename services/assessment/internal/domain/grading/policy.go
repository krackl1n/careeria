package grading

import (
	"fmt"
	"regexp"
	"slices"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/assessmenttype"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/score"
)

var algorithmVersion = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*$`)

type Policy struct {
	kind            Kind
	version         string
	automaticWeight score.Percentage
	manualWeight    score.Percentage
	criteria        []Criterion
}

func NewStrictAuto(version string) (Policy, error) {
	p := Policy{kind: StrictAuto, version: version, automaticWeight: score.Full}
	if err := p.Validate(); err != nil {
		return Policy{}, err
	}
	return p, nil
}

func NewWeighted(version string, automatic, manual score.Percentage, criteria []Criterion) (Policy, error) {
	p := Policy{
		kind:            Weighted,
		version:         version,
		automaticWeight: automatic,
		manualWeight:    manual,
		criteria:        slices.Clone(criteria),
	}
	if err := p.Validate(); err != nil {
		return Policy{}, err
	}
	return p, nil
}

func NewLiveCodingRubric(version string, criteria []Criterion) (Policy, error) {
	p := Policy{
		kind:         LiveCodingRubric,
		version:      version,
		manualWeight: score.Full,
		criteria:     slices.Clone(criteria),
	}
	if err := p.Validate(); err != nil {
		return Policy{}, err
	}
	return p, nil
}

func (p Policy) Kind() Kind                        { return p.kind }
func (p Policy) AlgorithmVersion() string          { return p.version }
func (p Policy) AutomaticWeight() score.Percentage { return p.automaticWeight }
func (p Policy) ManualWeight() score.Percentage    { return p.manualWeight }
func (p Policy) Criteria() []Criterion             { return slices.Clone(p.criteria) }
func (p Policy) Configured() bool                  { return p.kind != "" }

func (p Policy) Validate() error {
	if !p.kind.Valid() || !algorithmVersion.MatchString(p.version) {
		return fmt.Errorf("%w: scoring kind and algorithm version are required", domain.ErrInvalid)
	}
	if err := p.automaticWeight.Validate(); err != nil {
		return fmt.Errorf("automatic weight: %w", err)
	}
	if err := p.manualWeight.Validate(); err != nil {
		return fmt.Errorf("manual weight: %w", err)
	}
	if uint64(p.automaticWeight)+uint64(p.manualWeight) != uint64(score.Full) {
		return fmt.Errorf("%w: scoring weights must sum to 10000", domain.ErrInvalid)
	}
	seen := make(map[string]bool, len(p.criteria))
	for _, c := range p.criteria {
		if err := c.Validate(); err != nil {
			return err
		}
		if seen[c.Key] {
			return fmt.Errorf("%w: duplicate criterion %s", domain.ErrInvalid, c.Key)
		}
		seen[c.Key] = true
	}
	if p.manualWeight == 0 && len(p.criteria) > 0 {
		return fmt.Errorf("%w: automatic-only scoring cannot contain a manual rubric", domain.ErrInvalid)
	}
	return nil
}

func (p Policy) RequireReady(kind assessmenttype.Type) error {
	if err := p.Validate(); err != nil {
		return err
	}
	if !kind.Valid() {
		return fmt.Errorf("%w: assessment type is required", domain.ErrInvalid)
	}
	if p.kind == LiveCodingRubric && kind != assessmenttype.LiveCoding {
		return fmt.Errorf("%w: live coding rubric requires LIVE_CODING", domain.ErrInvalid)
	}
	if p.manualWeight > 0 {
		var sum uint64
		for _, c := range p.criteria {
			sum += uint64(c.Weight)
		}
		if sum != uint64(score.Full) {
			return fmt.Errorf("%w: manual criterion weights must sum to 10000", domain.ErrNotReady)
		}
	}
	return nil
}

func (p Policy) ReviewNumerator(scores []ReviewScore) (uint64, error) {
	if p.manualWeight == 0 || len(p.criteria) == 0 {
		return 0, fmt.Errorf("%w: scoring policy has no manual rubric", domain.ErrState)
	}
	if len(scores) != len(p.criteria) {
		return 0, fmt.Errorf("%w: every rubric criterion must be assessed", domain.ErrInvalid)
	}
	weights := make(map[string]score.Percentage, len(p.criteria))
	for _, c := range p.criteria {
		weights[c.Key] = c.Weight
	}
	seen := make(map[string]bool, len(scores))
	var sum uint64
	for _, rating := range scores {
		if err := rating.Validate(); err != nil {
			return 0, err
		}
		weight, ok := weights[rating.CriterionKey]
		if !ok || seen[rating.CriterionKey] {
			return 0, fmt.Errorf("%w: unknown or duplicate review criterion %s", domain.ErrInvalid, rating.CriterionKey)
		}
		seen[rating.CriterionKey] = true
		sum += uint64(rating.Score) * uint64(weight)
	}
	return sum, nil
}
