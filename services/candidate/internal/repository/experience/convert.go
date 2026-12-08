package experience

import (
	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
)

func toDomain(m row) (*domain.Experience, error) {
	return &domain.Experience{
		ID:          m.ID,
		CandidateID: m.CandidateID,

		Version:   m.Version,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,

		Employment: domain.Employment{
			CompanyName: m.CompanyName,
			CompanyID:   postgres.UUIDValue(m.CompanyID),
			Title:       m.Title,
			Description: m.Description,
			StartedOn:   postgres.DateValue(m.StartedOn),
			EndedOn:     postgres.DateValue(m.EndedOn),
		},
	}, nil
}
