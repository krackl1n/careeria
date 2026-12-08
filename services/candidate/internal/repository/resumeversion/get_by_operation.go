package resumeversion

import (
	"context"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

func (r *PostgresRepository) GetByOperation(ctx context.Context, id uuid.UUID) (*domain.Version, error) {
	const getByOperationQuery = `
SELECT t.id,
       t.resume_id,
       t.ordinal,
       t.operation_id,
       t.request_hash,
       t.file_id,
       t.status,
       t.original_filename,
       t.verified_mime_type,
       t.verified_size_bytes,
       t.verified_checksum,
       t.ready_at,
       t.version,
       t.created_at,
       t.updated_at
FROM public.resume_versions t
WHERE t.operation_id = $1
`

	source := r.client.Executor(ctx).QueryRow(ctx, getByOperationQuery, id)
	m, err := scan(source)
	if err != nil {
		return nil, apperr.Wrap("resumeversion.GetByOperation", err)
	}

	return toDomain(m)
}
