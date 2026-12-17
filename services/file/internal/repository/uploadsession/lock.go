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

func (r *PostgresRepository) Lock(ctx context.Context, id uuid.UUID) (*domain.Session, error) {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return nil, fmt.Errorf("lock uploadsession: %w", repository.ErrTransactionRequired)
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
WHERE id = $1
FOR UPDATE
`
	m, err := scan(r.client.Executor(ctx).QueryRow(ctx, query, id))
	if err != nil {
		return nil, repository.Errors.Translate("uploadsession.Lock", err)
	}
	return toDomain(m), nil
}
