package binding

import (
	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/file/internal/domain/binding"
)

func toDomain(m row) *domain.Binding {
	return &domain.Binding{
		ID:                 m.ID,
		FileID:             m.FileID,
		OwnerService:       m.OwnerService,
		ResourceType:       m.ResourceType,
		ResourceID:         m.ResourceID,
		BindOperationID:    m.BindOperationID,
		ReleaseOperationID: postgres.UUIDValue(m.ReleaseOperationID),
		Status:             domain.Status(m.Status),
		Version:            m.Version,
		CreatedAt:          m.CreatedAt.UTC(),
		UpdatedAt:          m.UpdatedAt.UTC(),
		ReleasedAt:         m.ReleasedAt.Time.UTC()}
}
