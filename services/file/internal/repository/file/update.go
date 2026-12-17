package file

import (
	"context"
	"fmt"

	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/file/internal/domain"
	domain "github.com/krackl1n/careeria/services/file/internal/domain/file"
	"github.com/krackl1n/careeria/services/file/internal/repository"
)

const updateQuery = `
UPDATE public.files
SET
    state = $5,
    verified_mime_type = $10,
    verified_size_bytes = $11,
    verified_checksum = $12,
    storage_version_id = NULLIF($14, ''),
    rejection_code = NULLIF($15, ''),
    version = $16,
    updated_at = $18,
    ready_at = $19,
    deleted_at = $20
WHERE id = $1 AND version = $2 AND state <> 'DELETED'
    AND owner_identity_id IS NOT DISTINCT FROM $3
    AND purpose IS NOT DISTINCT FROM $4
    AND declared_filename IS NOT DISTINCT FROM $6
    AND declared_mime_type IS NOT DISTINCT FROM NULLIF($7, '')
    AND declared_size_bytes IS NOT DISTINCT FROM $8
    AND declared_checksum IS NOT DISTINCT FROM NULLIF($9, '')
    AND storage_object_key IS NOT DISTINCT FROM $13
    AND created_at IS NOT DISTINCT FROM $17
    AND (storage_version_id IS NULL OR storage_version_id = NULLIF($14, ''))
`

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.File, expected int64) error {
	if entity == nil || expected < 1 || entity.Version <= expected {
		return fmt.Errorf("file.Update: %w", repository.ErrInvalid)
	}
	var verifiedMIME, verifiedChecksum *string
	var verifiedSize *int64
	if entity.Verified != nil {
		verifiedMIME = &entity.Verified.MIMEType
		verifiedSize = &entity.Verified.SizeBytes
		verifiedChecksum = &entity.Verified.SHA256
	}

	tag, err := r.client.Executor(ctx).Exec(
		ctx,
		updateQuery,
		entity.ID,
		expected,
		entity.OwnerIdentityID,
		entity.Purpose,
		string(entity.State),
		entity.DeclaredFilename,
		entity.Declared.MIMEType,
		entity.Declared.SizeBytes,
		entity.Declared.SHA256,
		verifiedMIME,
		verifiedSize,
		verifiedChecksum,
		entity.StorageObjectKey,
		entity.StorageVersionID,
		entity.RejectionCode,
		entity.Version,
		entity.CreatedAt,
		entity.UpdatedAt,
		postgres.OptionalTime(entity.ReadyAt),
		postgres.OptionalTime(entity.DeletedAt),
	)
	if err != nil {
		return repository.Errors.Translate("file.Update", err)
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("file.Update: %w", errorsdomain.ErrConflict)
	}
	return nil
}
