package file

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	domain "github.com/krackl1n/careeria/services/file/internal/domain/file"
	"github.com/krackl1n/careeria/services/file/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) Lock(ctx context.Context, id uuid.UUID) (*domain.File, error) {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return nil, fmt.Errorf("lock file: %w", repository.ErrTransactionRequired)
	}
	const query = `
SELECT
    id,
    owner_identity_id,
    purpose,
    state,
    declared_filename,
    declared_mime_type,
    declared_size_bytes,
    declared_checksum,
    verified_mime_type,
    verified_size_bytes,
    verified_checksum,
    storage_object_key,
    storage_version_id,
    rejection_code,
    version,
    created_at,
    updated_at,
    ready_at,
    deleted_at
FROM public.files
WHERE id = $1
FOR UPDATE
`
	m, err := scan(r.client.Executor(ctx).QueryRow(ctx, query, id))
	if err != nil {
		return nil, repository.Errors.Translate("file.Lock", err)
	}
	return toDomain(m), nil
}
