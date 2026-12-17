package grading

import (
	"fmt"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/score"
)

type ReviewScore struct {
	CriterionKey string
	Score        score.Percentage
}

func (s ReviewScore) Validate() error {
	if !criterionKey.MatchString(s.CriterionKey) {
		return fmt.Errorf("%w: review criterion key is required", domain.ErrInvalid)
	}
	if err := s.Score.Validate(); err != nil {
		return fmt.Errorf("review criterion %s: %w", s.CriterionKey, err)
	}
	return nil
}
