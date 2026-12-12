package uploadsession

import (
	"context"
	"fmt"
	"time"

	pgx "github.com/jackc/pgx/v5"

	domain "github.com/krackl1n/careeria/services/file/internal/domain/uploadsession"
	"github.com/krackl1n/careeria/services/file/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) LockReconcile(ctx context.Context, before time.Time, limit int) ([]*domain.Session, error) {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return nil, fmt.Errorf("uploadsession.LockReconcile: %w", repository.ErrTransactionRequired)
	}
	if limit < 1 {
		return nil, fmt.Errorf("uploadsession.LockReconcile: positive limit required: %w", repository.ErrInvalid)
	}
	const query = `
SELECT
    id,
    file_id,
    initial_binding_id,
    caller_service,
    begin_operation_id,
    request_hash,
    state,
    multipart_upload_id,
    expires_at,
    last_upload_url_expires_at,
    version,
    created_at,
    updated_at
FROM public.upload_sessions
WHERE state IN ('INITIALIZING','COMPLETING') AND updated_at <= $1
ORDER BY updated_at, id
LIMIT $2
FOR UPDATE SKIP LOCKED
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, before, limit)
	if err != nil {
		return nil, repository.Errors.Translate("uploadsession.lock_reconcile", err)
	}
	defer rows.Close()
	result := make([]*domain.Session, 0)
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return nil, repository.Errors.Translate("scan uploadsession", err)
		}
		result = append(result, toDomain(m))
	}
	return result, repository.Errors.Translate("read uploadsession", rows.Err())
}
