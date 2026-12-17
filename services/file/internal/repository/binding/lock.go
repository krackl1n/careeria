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

func (r *PostgresRepository) Lock(ctx context.Context, id uuid.UUID) (*domain.Binding, error) {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return nil, fmt.Errorf("lock binding: %w", repository.ErrTransactionRequired)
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
WHERE id = $1
FOR UPDATE
`
	m, err := scan(r.client.Executor(ctx).QueryRow(ctx, query, id))
	if err != nil {
		return nil, repository.Errors.Translate("binding.Lock", err)
	}
	return toDomain(m), nil
}
