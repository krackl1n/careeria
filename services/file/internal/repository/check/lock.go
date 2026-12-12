package check

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	domain "github.com/krackl1n/careeria/services/file/internal/domain/check"
	"github.com/krackl1n/careeria/services/file/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) Lock(ctx context.Context, id uuid.UUID) (*domain.Check, error) {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return nil, fmt.Errorf("lock check: %w", repository.ErrTransactionRequired)
	}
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
FOR UPDATE
`
	m, err := scan(r.client.Executor(ctx).QueryRow(ctx, query, id))
	if err != nil {
		return nil, repository.Errors.Translate("check.Lock", err)
	}
	return toDomain(m), nil
}
