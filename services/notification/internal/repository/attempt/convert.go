package attempt

import (
	domain "github.com/krackl1n/careeria/services/notification/internal/domain/attempt"
)

func toDomain(m row) *domain.Attempt {
	return &domain.Attempt{
		ID:                m.ID,
		JobID:             m.JobID,
		Ordinal:           m.Ordinal,
		LeaseToken:        m.LeaseToken,
		Status:            domain.Status(m.Status),
		ProviderMessageID: m.ProviderMessageID.String,
		ErrorClass:        m.ErrorClass.String,
		StartedAt:         m.StartedAt.UTC(),
		FinishedAt:        m.FinishedAt.Time.UTC(),
	}
}
