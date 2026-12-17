package verification

import (
	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/company/internal/domain/registration"
	domain "github.com/krackl1n/careeria/services/company/internal/domain/verification"
)

func toDomain(m row) *domain.Request {
	return &domain.Request{
		ID:             m.ID,
		CompanyID:      m.CompanyID,
		SubmittedBy:    m.SubmittedBy,
		Ordinal:        m.Ordinal,
		Status:         domain.Status(m.Status),
		SubmittedAt:    m.SubmittedAt.UTC(),
		DecidedBy:      postgres.UUIDValue(m.DecidedBy),
		DecidedAt:      m.DecidedAt.Time.UTC(),
		DecisionReason: m.DecisionReason.String,
		Version:        m.Version,
		SubmittedRegistration: registration.Details{
			LegalName: m.LegalName,
			Country:   m.Country,
			Number:    m.Number,
		},
	}
}
