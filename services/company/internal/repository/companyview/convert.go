package companyview

import (
	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/company/internal/domain/company"
	"github.com/krackl1n/careeria/services/company/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/company/internal/domain/registration"
	"github.com/krackl1n/careeria/services/company/internal/domain/verification"
)

func toDomain(m row) readmodel.Company {
	latest := &verification.Request{Status: verification.Status(m.VerificationStatus.String), DecidedAt: m.DecidedAt.Time.UTC()}
	return readmodel.Company{
		Company: &domain.Company{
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
		},
		VerificationState:           latest.VerificationState(),
		VerifiedAt:                  latest.VerifiedAt(),
		LatestVerificationRequestID: postgres.UUIDValue(m.VerificationID),
	}
}
