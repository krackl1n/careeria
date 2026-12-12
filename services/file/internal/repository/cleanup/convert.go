package cleanup

import (
	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/file/internal/domain/cleanup"
)

func toDomain(m row) *domain.Job {
	return &domain.Job{
		ID:            m.ID,
		FileID:        m.FileID,
		OperationID:   m.OperationID,
		Reason:        m.Reason,
		State:         domain.State(m.State),
		Attempts:      m.Attempts,
		NotBefore:     m.NotBefore.UTC(),
		NextAttemptAt: m.NextAttemptAt.Time.UTC(),
		LeaseToken:    postgres.UUIDValue(m.LeaseToken),
		LeaseUntil:    m.LeaseUntil.Time.UTC(),
		LastErrorCode: m.LastErrorCode.String,
		Version:       m.Version,
		CreatedAt:     m.CreatedAt.UTC(),
		UpdatedAt:     m.UpdatedAt.UTC(),
	}
}
