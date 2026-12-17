package review

import (
	"fmt"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/grading"
	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/review"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/score"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func toDomain(m row) (*domain.Review, error) {
	if len(m.Keys) != len(m.Scores) {
		return nil, fmt.Errorf("review scores decode: %w", repository.ErrInvalid)
	}

	scores := make([]grading.ReviewScore, len(m.Keys))
	for i, key := range m.Keys {
		scores[i] = grading.ReviewScore{CriterionKey: key, Score: score.Percentage(m.Scores[i])}
	}

	return &domain.Review{
		ID:                 m.ID,
		SessionID:          m.SessionID,
		ReviewerIdentityID: m.ReviewerIdentityID,
		Feedback:           m.Feedback,
		Scores:             scores,
		Version:            m.Version,
		CreatedAt:          m.CreatedAt.UTC(),
		UpdatedAt:          m.UpdatedAt.UTC(),
	}, nil
}
