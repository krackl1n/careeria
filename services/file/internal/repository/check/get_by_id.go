package check

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain/check"
	"github.com/krackl1n/careeria/services/file/internal/repository"
)

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Check, error) {
	const query = `
SELECT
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
WHERE id = $1
`
	m, err := scan(r.client.Executor(ctx).QueryRow(ctx, query, id))
	if err != nil {
		return nil, repository.Errors.Translate("check.GetByID", err)
	}
	return toDomain(m), nil
}
