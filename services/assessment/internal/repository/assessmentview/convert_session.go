package assessmentview

import (
	"fmt"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/evaluation"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/score"
	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/session"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func toSession(m row) (*domain.Session, error) {
	entity := &domain.Session{
		ID:                  m.ID,
		RevisionID:          m.RevisionID,
		CandidateID:         m.CandidateID,
		ApplicationID:       m.ApplicationID,
		Status:              domain.Status(m.Status),
		ValidUntil:          m.ValidUntil.UTC(),
		StartedAt:           m.StartedAt.Time.UTC(),
		ExpiresAt:           m.ExpiresAt.Time.UTC(),
		SubmittedAt:         m.SubmittedAt.Time.UTC(),
		Version:             m.Version,
		CreatedAt:           m.CreatedAt.UTC(),
		UpdatedAt:           m.UpdatedAt.UTC(),
		ReviewerIdentityIDs: m.Reviewers,
	}
	if m.EvaluatedAt.Valid {
		result, err := evaluation.New(m.ID, m.RevisionID, m.EvaluationVersion.Int64, score.Percentage(m.FinalScore.Int32), m.Passed.Bool, m.AlgorithmVersion.String, m.SubmissionIDs, m.ReviewIDs, m.EvaluatedAt.Time)
		if err != nil {
			return nil, fmt.Errorf("session result decode: %w", repository.ErrInvalid)
		}

		entity.Result = &result
	}

	return entity, nil
}
