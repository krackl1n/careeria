package binding

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain/binding"
	"github.com/krackl1n/careeria/services/file/internal/repository"
)

func (r *PostgresRepository) ListByFile(ctx context.Context, fileID uuid.UUID) ([]*domain.Binding, error) {
	const query = `
SELECT
    id,
    file_id,
    owner_service,
    resource_type,
    resource_id,
    bind_operation_id,
    release_operation_id,
    status,
    version,
    created_at,
    updated_at,
    released_at
FROM public.file_bindings
WHERE file_id = $1
ORDER BY id
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, fileID)
	if err != nil {
		return nil, repository.Errors.Translate("binding.list_by_file", err)
	}
	defer rows.Close()
	result := make([]*domain.Binding, 0)
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return nil, repository.Errors.Translate("scan binding", err)
		}
		result = append(result, toDomain(m))
	}
	return result, repository.Errors.Translate("read binding", rows.Err())
}
