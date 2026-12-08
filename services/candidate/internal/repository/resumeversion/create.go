package resumeversion

import (
	"context"

	"github.com/krackl1n/careeria/apperr"
	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Version) error {
	const createQuery = `
INSERT INTO public.resume_versions(id, resume_id, ordinal, operation_id, request_hash, file_id, status, original_filename, verified_mime_type, verified_size_bytes, verified_checksum, ready_at, VERSION, created_at, updated_at)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
`

	if entity == nil {
		return apperr.Wrap("resumeversion.Create", errorsdomain.ErrInvalid)
	}

	s := (*entity)
	if s.Version != 1 {
		return apperr.Wrap("resumeversion.Create", errorsdomain.ErrInvalid)
	}

	var mime, checksum *string
	var size *int64
	if s.Verified != nil {
		mime = &s.Verified.MIMEType
		size = &s.Verified.SizeBytes
		checksum = &s.Verified.Checksum
	}

	_, err := r.client.Executor(ctx).Exec(ctx, createQuery, s.ID,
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
		s.UpdatedAt)
	return repository.Errors.Translate("create resumeversion", err)
}
