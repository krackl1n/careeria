package uploadsession

import (
	"context"
	"fmt"

	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/file/internal/domain"
	domain "github.com/krackl1n/careeria/services/file/internal/domain/uploadsession"
	"github.com/krackl1n/careeria/services/file/internal/repository"
)

const updateQuery = `
UPDATE public.upload_sessions
SET
    state = $8,
    multipart_upload_id = NULLIF($9, ''),
    last_upload_url_expires_at = $11,
    version = $12,
    updated_at = $14
WHERE id = $1 AND version = $2
    AND file_id IS NOT DISTINCT FROM $3
    AND initial_binding_id IS NOT DISTINCT FROM $4
    AND caller_service IS NOT DISTINCT FROM $5
    AND begin_operation_id IS NOT DISTINCT FROM $6
    AND request_hash IS NOT DISTINCT FROM $7
    AND expires_at IS NOT DISTINCT FROM $10
    AND created_at IS NOT DISTINCT FROM $13
    AND (multipart_upload_id IS NULL OR multipart_upload_id = NULLIF($9, ''))
    AND (last_upload_url_expires_at IS NULL OR last_upload_url_expires_at <= $11)
`

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.Session, expected int64) error {
	if entity == nil || expected < 1 || entity.Version <= expected {
		return fmt.Errorf("uploadsession.Update: %w", repository.ErrInvalid)
	}

	tag, err := r.client.Executor(ctx).Exec(
		ctx,
		updateQuery,
		entity.ID,
		expected,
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
	if err != nil {
		return repository.Errors.Translate("uploadsession.Update", err)
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("uploadsession.Update: %w", errorsdomain.ErrConflict)
	}
	return nil
}
