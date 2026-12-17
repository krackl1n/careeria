package revision

import (
	"fmt"
	"time"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/assessmenttype"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/score"
)

type Configuration struct {
	AssessmentType      assessmenttype.Type
	ScoringPolicy       grading.Policy
	TimeLimit           time.Duration
	PassingThreshold    score.Percentage
	HasPassingThreshold bool
}

func (c Configuration) ValidateDraft() error {
	if c.AssessmentType != "" && !c.AssessmentType.Valid() {
		return fmt.Errorf("%w: unknown assessment type", domain.ErrInvalid)
	}
	if c.TimeLimit != 0 && (c.TimeLimit < 10*time.Minute || c.TimeLimit > 72*time.Hour || c.TimeLimit%time.Minute != 0) {
		return fmt.Errorf("%w: time limit must be whole minutes between 10 and 4320", domain.ErrInvalid)
	}
	if err := c.PassingThreshold.Validate(); err != nil {
		return fmt.Errorf("passing threshold: %w", err)
	}
	if !c.HasPassingThreshold && c.PassingThreshold != 0 {
		return fmt.Errorf("%w: a threshold value requires presence", domain.ErrInvalid)
	}
	if c.ScoringPolicy.Configured() {
		return c.ScoringPolicy.Validate()
	}
	return nil
}

func (c Configuration) RequireReady() error {
	if err := c.ValidateDraft(); err != nil {
		return err
	}
	if !c.AssessmentType.Valid() || c.TimeLimit == 0 || !c.HasPassingThreshold || !c.ScoringPolicy.Configured() {
		return fmt.Errorf("%w: revision configuration is incomplete", domain.ErrNotReady)
	}
	return c.ScoringPolicy.RequireReady(c.AssessmentType)
}
