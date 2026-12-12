package binding

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/file/internal/domain/binding"
	"github.com/krackl1n/careeria/services/file/internal/repository"
)

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Binding, error) {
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
WHERE id = $1
`
	m, err := scan(r.client.Executor(ctx).QueryRow(ctx, query, id))
	if err != nil {
		return nil, repository.Errors.Translate("binding.GetByID", err)
	}
	return toDomain(m), nil
}
