package file

import (
	"github.com/krackl1n/careeria/services/file/internal/domain/content"
	domain "github.com/krackl1n/careeria/services/file/internal/domain/file"
)

func toDomain(m row) *domain.File {
	declaration := content.Declaration{
		MIMEType: m.DeclaredMIME.String,
		SHA256:   m.DeclaredChecksum.String,
	}
	if m.DeclaredSize.Valid {
		size := m.DeclaredSize.Int64
		declaration.SizeBytes = &size
	}
	var metadata *content.Metadata
	if m.VerifiedMIME.Valid {
		metadata = &content.Metadata{
			MIMEType:  m.VerifiedMIME.String,
			SizeBytes: m.VerifiedSize.Int64,
			SHA256:    m.VerifiedChecksum.String,
		}
	}
	return &domain.File{
		ID:               m.ID,
		OwnerIdentityID:  m.OwnerIdentityID,
		Purpose:          m.Purpose,
		State:            domain.State(m.State),
		DeclaredFilename: m.DeclaredFilename,
		StorageObjectKey: m.StorageObjectKey,
		StorageVersionID: m.StorageVersionID.String,
		RejectionCode:    m.RejectionCode.String,
		Version:          m.Version,
		CreatedAt:        m.CreatedAt.UTC(),
		UpdatedAt:        m.UpdatedAt.UTC(),
		ReadyAt:          m.ReadyAt.Time.UTC(),
		DeletedAt:        m.DeletedAt.Time.UTC(),
		Declared:         declaration,
		Verified:         metadata,
	}
}
