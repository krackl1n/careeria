package offer

import domain "github.com/krackl1n/careeria/services/hiring/internal/domain/offer"

func toDomain(m row) *domain.JobOffer {
	return &domain.JobOffer{
		ID:            m.ID,
		ApplicationID: m.ApplicationID,
		Compensation:  m.Compensation,
		Currency:      domain.Currency(m.Currency),
		Grade:         m.Grade,
		Status:        domain.OfferStatus(m.Status),
		ExpiresAt:     m.ExpiresAt,
		Version:       m.Version,
		CreatedAt:     m.CreatedAt,
		UpdatedAt:     m.UpdatedAt,
	}
}
