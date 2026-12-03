package resume

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func toDomain(m row) (*domain.Resume, error) {
	return &domain.Resume{
		ID:              m.ID,
		CandidateID:     m.CandidateID,
		Title:           m.Title,
		Language:        m.Language,
		Lifecycle:       domain.Lifecycle(m.Lifecycle),
		ActiveVersionID: pgutil.UUID(m.ActiveVersionID),
		Revision: value.Revision{
			Version:   m.Version,
			CreatedAt: m.CreatedAt,
			UpdatedAt: m.UpdatedAt,
		},
	}, nil
}
