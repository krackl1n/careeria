package runnerjob

import (
	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/runnerjob"
)

func toDomain(m row) (*domain.Job, error) {
	entity := &domain.Job{
		SubmissionID:      m.SubmissionID,
		RunnerOperationID: m.RunnerOperationID,
		Status:            domain.Status(m.Status),
		Attempts:          m.Attempts,
		NextAttemptAt:     m.NextAttemptAt.Time.UTC(),
		LeaseToken:        postgres.UUIDValue(m.LeaseToken),
		LeaseUntil:        m.LeaseUntil.Time.UTC(),
		LastErrorCode:     m.LastErrorCode,
		Version:           m.Version,
		CreatedAt:         m.CreatedAt.UTC(),
		UpdatedAt:         m.UpdatedAt.UTC(),
	}

	return entity, nil
}
