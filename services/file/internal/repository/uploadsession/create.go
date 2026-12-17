package uploadsession

import (
	"context"
	"fmt"

	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/file/internal/domain/uploadsession"
	"github.com/krackl1n/careeria/services/file/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Session) error {
	if entity == nil || entity.Version != 1 {
		return fmt.Errorf("uploadsession.Create: %w", repository.ErrInvalid)
	}

	const query = `
INSERT INTO public.upload_sessions (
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
)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    NULLIF($8, ''),
    $9,
    $10,
    $11,
    $12,
    $13
)
`
	_, err := r.client.Executor(ctx).Exec(
		ctx,
		query,
		entity.ID,
		entity.FileID,
		entity.InitialBindingID,
		entity.CallerService,
		entity.BeginOperationID,
		entity.RequestHash,
		string(entity.State),
		entity.MultipartUploadID,
		entity.ExpiresAt,
		postgres.OptionalTime(entity.LastUploadURLExpiresAt),
		entity.Version,
		entity.CreatedAt,
		entity.UpdatedAt,
	)
	return repository.Errors.Translate("uploadsession.Create", err)
}
