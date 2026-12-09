package resumeversion

import (
	"context"
	"time"

	"github.com/krackl1n/careeria/apperr"
	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
)

func (r *PostgresRepository) FindUnfinished(ctx context.Context, before time.Time, limit int) ([]*domain.Version, error) {
	const findUnfinishedQuery = `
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
WHERE t.status IN ('UPLOADING',
                   'CHECKING')
    AND t.updated_at <= $1
ORDER BY t.updated_at,
         t.id
LIMIT $2
`

	if before.IsZero() || limit < 1 || limit > 100 {
		return nil, apperr.Wrap("resumeversion.FindUnfinished", errorsdomain.ErrInvalid)
	}

	rows, err := r.client.Executor(ctx).Query(ctx, findUnfinishedQuery, before, limit)
	if err != nil {
		return nil, repository.Errors.Translate("find unfinished uploads", err)
	}

	defer rows.Close()
	result := []*domain.Version{}
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return nil, apperr.Wrap("resumeversion.FindUnfinished", err)
		}

		entity, err := toDomain(m)
		if err != nil {
			return nil, apperr.Wrap("resumeversion.FindUnfinished", err)
		}

		result = append(result, entity)
	}

	return result, repository.Errors.Translate("find unfinished uploads", rows.Err())
}
