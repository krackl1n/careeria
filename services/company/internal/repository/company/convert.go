package company

import (
	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/domain/registration"
)

func toDomain(m row) *domain.Company {
	return &domain.Company{
		ID:          m.ID,
		Lifecycle:   domain.Lifecycle(m.Lifecycle),
		BlockedAt:   m.BlockedAt.Time.UTC(),
		BlockedBy:   postgres.UUIDValue(m.BlockedBy),
		BlockReason: m.BlockReason.String,
		Version:     m.Version,
		CreatedAt:   m.CreatedAt.UTC(),
		UpdatedAt:   m.UpdatedAt.UTC(),
		Profile: domain.Profile{
			Name:        m.Name,
			Description: m.Description.String,
			WebsiteURL:  m.WebsiteURL.String,
			Registration: registration.Details{
				LegalName: m.LegalName.String,
				Country:   m.Country.String,
				Number:    m.Number.String,
			},
		},
	}
}
