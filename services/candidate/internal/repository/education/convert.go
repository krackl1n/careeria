package education

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/education"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func toDomain(m row) (*domain.Education, error) {
	return &domain.Education{
		ID:          m.ID,
		CandidateID: m.CandidateID,
		Revision: value.Revision{
			Version:   m.Version,
			CreatedAt: m.CreatedAt,
			UpdatedAt: m.UpdatedAt,
		},
		Studies: domain.Studies{
			Institution:  m.Institution,
			Program:      m.Program,
			Degree:       m.Degree,
			FieldOfStudy: m.FieldOfStudy,
			StartedOn:    pgutil.DomainDate(m.StartedOn),
			EndedOn:      pgutil.DomainDate(m.EndedOn),
		},
	}, nil
}
