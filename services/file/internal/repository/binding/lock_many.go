package binding

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	domain "github.com/krackl1n/careeria/services/file/internal/domain/binding"
	"github.com/krackl1n/careeria/services/file/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) LockMany(ctx context.Context, ids []uuid.UUID) ([]*domain.Binding, error) {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return nil, fmt.Errorf("binding.LockMany: %w", repository.ErrTransactionRequired)
	}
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
WHERE id = ANY($1::uuid[])
ORDER BY id
FOR UPDATE
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, ids)
	if err != nil {
		return nil, repository.Errors.Translate("binding.LockMany", err)
	}
	defer rows.Close()
	result := make([]*domain.Binding, 0, len(ids))
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return nil, repository.Errors.Translate("scan locked binding", err)
		}
		result = append(result, toDomain(m))
	}
	return result, repository.Errors.Translate("read locked binding", rows.Err())
}
