package resumeversion

import (
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

func toDomain(m row) (*domain.Version, error) {
	var verified *domain.Metadata
	if m.MIME.Valid && m.Size.Valid && m.Checksum.Valid {
		verified = &domain.Metadata{
			MIMEType:  m.MIME.String,
			SizeBytes: m.Size.Int64,
			Checksum:  m.Checksum.String,
		}
	}

	return &domain.Version{
		ID:               m.ID,
		ResumeID:         m.ResumeID,
		OperationID:      m.OperationID,
		Ordinal:          m.Ordinal,
		RequestHash:      m.RequestHash,
		OriginalFilename: m.OriginalFilename,
		Status:           domain.Status(m.Status),
		FileID:           pgutil.UUID(m.FileID),
		ReadyAt:          m.ReadyAt,
		Revision: value.Revision{
			Version:   m.Version,
			CreatedAt: m.CreatedAt,
			UpdatedAt: m.UpdatedAt,
		},
		Verified: verified,
	}, nil
}
