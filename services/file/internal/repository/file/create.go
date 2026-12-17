package file

import (
	"context"
	"fmt"

	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/file/internal/domain/file"
	"github.com/krackl1n/careeria/services/file/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.File) error {
	if entity == nil || entity.Version != 1 {
		return fmt.Errorf("file.Create: %w", repository.ErrInvalid)
	}
	var verifiedMIME, verifiedChecksum *string
	var verifiedSize *int64
	if entity.Verified != nil {
		verifiedMIME = &entity.Verified.MIMEType
		verifiedSize = &entity.Verified.SizeBytes
		verifiedChecksum = &entity.Verified.SHA256
	}

	const query = `
INSERT INTO public.files (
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
)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    NULLIF($6, ''),
    $7,
    NULLIF($8, ''),
    $9,
    $10,
    $11,
    $12,
    NULLIF($13, ''),
    NULLIF($14, ''),
    $15,
    $16,
    $17,
    $18,
    $19
)
`
	_, err := r.client.Executor(ctx).Exec(
		ctx,
		query,
		entity.ID,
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
	return repository.Errors.Translate("file.Create", err)
}
