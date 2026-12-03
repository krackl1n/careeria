package resumeversion

import (
	"context"

	errorsdomain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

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

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.Version, expected int64) error {
	if entity == nil || expected < 1 {
		return errorsdomain.ErrInvalid
	}

	s := (*entity)
	if s.Version-1 != expected {
		return errorsdomain.ErrConflict
	}

	args, err := values(s)
	if err != nil {
		return err
	}

	args = append(args, expected)
	tag, err := r.client.Executor(ctx).Exec(ctx, updateQuery, args...)
	if err != nil {
		return pgutil.Error("update resumeversion", err)
	}

	if tag.RowsAffected() != 1 {
		return errorsdomain.ErrConflict
	}

	return nil
}
