package experience

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func toDomain(m row) (*domain.Experience, error) {
	return &domain.Experience{
		ID:          m.ID,
		CandidateID: m.CandidateID,
		Revision: value.Revision{
			Version:   m.Version,
			CreatedAt: m.CreatedAt,
			UpdatedAt: m.UpdatedAt,
		},
		Employment: domain.Employment{
			CompanyName: m.CompanyName,
			CompanyID:   pgutil.UUID(m.CompanyID),
			Title:       m.Title,
			Description: m.Description,
			StartedOn:   *pgutil.DomainDate(m.StartedOn),
			EndedOn:     pgutil.DomainDate(m.EndedOn),
		},
	}, nil
}
