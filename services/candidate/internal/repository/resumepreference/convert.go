package resumepreference

import (
	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resumepreference"
)

func toDomain(m row) (*domain.Preference, error) {
	return &domain.Preference{
		CandidateID:     m.CandidateID,
		PrimaryResumeID: postgres.UUID(m.PrimaryResumeID),

		Version:   m.Version,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}, nil
}
