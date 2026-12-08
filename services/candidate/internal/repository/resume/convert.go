package resume

import (
	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
)

func toDomain(m row) (*domain.Resume, error) {
	return &domain.Resume{
		ID:              m.ID,
		CandidateID:     m.CandidateID,
		Title:           m.Title,
		Language:        m.Language,
		Lifecycle:       domain.Lifecycle(m.Lifecycle),
		ActiveVersionID: postgres.UUID(m.ActiveVersionID),

		Version:   m.Version,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}, nil
}
