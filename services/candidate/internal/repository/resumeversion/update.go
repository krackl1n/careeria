package resumeversion

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.Version, expected int64) error {
	const updateQuery = `
UPDATE public.resume_versions
SET file_id = $6,
    status = $7,
    verified_mime_type = $9,
    verified_size_bytes = $10,
    verified_checksum = $11,
    ready_at = $12,
    VERSION = $13,
              updated_at = $15
WHERE id = $1
    AND resume_id = $2
    AND ordinal = $3
    AND operation_id = $4
    AND request_hash = $5
    AND original_filename = $8
    AND created_at = $14
    AND VERSION = $16
    AND status IN ('UPLOADING',
                   'CHECKING')
    AND (file_id IS NULL
         OR file_id = $6)
`

	if entity == nil || expected < 1 {
		return apperr.Wrap("resumeversion.Update", errorsdomain.ErrInvalid)
	}

	s := (*entity)
	if s.Version <= expected {
		return apperr.Wrap("resumeversion.Update", errorsdomain.ErrConflict)
	}

	var mime, checksum *string
	var size *int64
	if s.Verified != nil {
		mime = &s.Verified.MIMEType
		size = &s.Verified.SizeBytes
		checksum = &s.Verified.Checksum
	}

	tag, err := r.client.Executor(ctx).Exec(ctx, updateQuery, s.ID,
		s.ResumeID,
		s.Ordinal,
		s.OperationID,
		s.RequestHash,
		s.FileID,
		s.Status,
		s.OriginalFilename,
		mime,
		size,
		checksum,
		s.ReadyAt,
		s.Version,
		s.CreatedAt,
		s.UpdatedAt,
		expected)
	if err != nil {
		return repository.Errors.Translate("update resumeversion", err)
	}

	if tag.RowsAffected() != 1 {
		return apperr.Wrap("resumeversion.Update", errorsdomain.ErrConflict)
	}

	return nil
}
