package attachmentcleanup

import (
	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain/attachmentcleanup"
)

func toDomain(m row) *domain.Job {
	return &domain.Job{
		ID:                 m.ID,
		FileID:             m.FileID,
		MessageID:          m.MessageID,
		BindingID:          m.BindingID,
		BindOperationID:    m.BindOperationID,
		ReleaseOperationID: m.ReleaseOperationID,
		Reason:             m.Reason,
		State:              domain.State(m.State),
		Attempts:           m.Attempts,
		NotBefore:          m.NotBefore.UTC(),
		NextAttemptAt:      m.NextAttemptAt.Time.UTC(),
		LeaseToken:         uuid.UUID(m.LeaseToken.Bytes),
		LeaseUntil:         m.LeaseUntil.Time.UTC(),
		LastErrorCode:      m.LastErrorCode.String,
		Version:            m.Version,
		CreatedAt:          m.CreatedAt.UTC(),
		UpdatedAt:          m.UpdatedAt.UTC(),
	}
}

func optionalText(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}
