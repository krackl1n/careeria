package uploadsession

import (
	domain "github.com/krackl1n/careeria/services/file/internal/domain/uploadsession"
)

func toDomain(m row) *domain.Session {
	return &domain.Session{
		ID:                     m.ID,
		FileID:                 m.FileID,
		InitialBindingID:       m.InitialBindingID,
		CallerService:          m.CallerService,
		BeginOperationID:       m.BeginOperationID,
		RequestHash:            m.RequestHash,
		State:                  domain.State(m.State),
		MultipartUploadID:      m.MultipartUploadID.String,
		ExpiresAt:              m.ExpiresAt.UTC(),
		LastUploadURLExpiresAt: m.LastUploadURLExpiresAt.Time.UTC(),
		Version:                m.Version,
		CreatedAt:              m.CreatedAt.UTC(),
		UpdatedAt:              m.UpdatedAt.UTC(),
	}
}
