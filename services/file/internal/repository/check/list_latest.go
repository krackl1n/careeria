package check

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain/check"
	"github.com/krackl1n/careeria/services/file/internal/repository"
)

func (r *PostgresRepository) ListLatest(ctx context.Context, fileID uuid.UUID, objectVersionID string) ([]*domain.Check, error) {
	const query = `
SELECT DISTINCT ON (check_type)
    id,
    file_id,
    operation_id,
    check_type,
    storage_version_id,
    status,
    safe_result_code,
    created_at,
    started_at,
    completed_at
FROM public.file_checks
WHERE file_id = $1 AND storage_version_id = $2
ORDER BY check_type, ordinal DESC
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, fileID, objectVersionID)
	if err != nil {
		return nil, repository.Errors.Translate("check.list_latest", err)
	}
	defer rows.Close()
	result := make([]*domain.Check, 0)
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return nil, repository.Errors.Translate("scan check", err)
		}
		result = append(result, toDomain(m))
	}
	return result, repository.Errors.Translate("read check", rows.Err())
}
