package education

import (
	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/education"
)

func toDomain(m row) (*domain.Education, error) {
	return &domain.Education{
		ID:          m.ID,
		CandidateID: m.CandidateID,

		Version:   m.Version,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,

		Studies: domain.Studies{
			Institution:  m.Institution,
			Program:      m.Program,
			Degree:       m.Degree,
			FieldOfStudy: m.FieldOfStudy,
			StartedOn:    postgres.DateValue(m.StartedOn),
			EndedOn:      postgres.DateValue(m.EndedOn),
		},
	}, nil
}
