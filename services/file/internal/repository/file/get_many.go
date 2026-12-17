package file

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain/file"
	"github.com/krackl1n/careeria/services/file/internal/repository"
)

func (r *PostgresRepository) GetMany(ctx context.Context, ids []uuid.UUID) ([]*domain.File, error) {
	const query = `
SELECT
    id,
    owner_identity_id,
    purpose,
    state,
    declared_filename,
    declared_mime_type,
    declared_size_bytes,
    declared_checksum,
    verified_mime_type,
    verified_size_bytes,
    verified_checksum,
    storage_object_key,
    storage_version_id,
    rejection_code,
    version,
    created_at,
    updated_at,
    ready_at,
    deleted_at
FROM public.files
WHERE id = ANY($1::uuid[])
ORDER BY id
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, ids)
	if err != nil {
		return nil, repository.Errors.Translate("file.get_many", err)
	}
	defer rows.Close()
	result := make([]*domain.File, 0)
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return nil, repository.Errors.Translate("scan file", err)
		}
		result = append(result, toDomain(m))
	}
	return result, repository.Errors.Translate("read file", rows.Err())
}
