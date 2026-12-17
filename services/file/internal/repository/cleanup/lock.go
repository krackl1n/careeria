package cleanup

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	domain "github.com/krackl1n/careeria/services/file/internal/domain/cleanup"
	"github.com/krackl1n/careeria/services/file/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) Lock(ctx context.Context, id uuid.UUID) (*domain.Job, error) {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return nil, fmt.Errorf("lock cleanup: %w", repository.ErrTransactionRequired)
	}
	const query = `
SELECT
    id,
    file_id,
    operation_id,
    reason,
    state,
    attempts,
    not_before,
    next_attempt_at,
    lease_token,
    lease_until,
    last_error_code,
    version,
    created_at,
    updated_at
FROM public.file_cleanup_jobs
WHERE id = $1
FOR UPDATE
`
	m, err := scan(r.client.Executor(ctx).QueryRow(ctx, query, id))
	if err != nil {
		return nil, repository.Errors.Translate("cleanup.Lock", err)
	}
	return toDomain(m), nil
}
