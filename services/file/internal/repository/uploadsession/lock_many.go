package uploadsession

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	domain "github.com/krackl1n/careeria/services/file/internal/domain/uploadsession"
	"github.com/krackl1n/careeria/services/file/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) LockMany(ctx context.Context, ids []uuid.UUID) ([]*domain.Session, error) {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return nil, fmt.Errorf("uploadsession.LockMany: %w", repository.ErrTransactionRequired)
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
WHERE id = ANY($1::uuid[])
ORDER BY id
FOR UPDATE
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, ids)
	if err != nil {
		return nil, repository.Errors.Translate("uploadsession.LockMany", err)
	}
	defer rows.Close()
	result := make([]*domain.Session, 0, len(ids))
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return nil, repository.Errors.Translate("scan locked uploadsession", err)
		}
		result = append(result, toDomain(m))
	}
	return result, repository.Errors.Translate("read locked uploadsession", rows.Err())
}
