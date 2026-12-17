package binding

import (
	"context"
	"fmt"

	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/file/internal/domain"
	domain "github.com/krackl1n/careeria/services/file/internal/domain/binding"
	"github.com/krackl1n/careeria/services/file/internal/repository"
)

const updateQuery = `
UPDATE public.file_bindings
SET
    release_operation_id = $8,
    status = $9,
    version = $10,
    updated_at = $12,
    released_at = $13
WHERE id = $1 AND version = $2
    AND file_id IS NOT DISTINCT FROM $3
    AND owner_service IS NOT DISTINCT FROM $4
    AND resource_type IS NOT DISTINCT FROM $5
    AND resource_id IS NOT DISTINCT FROM $6
    AND bind_operation_id IS NOT DISTINCT FROM $7
    AND created_at IS NOT DISTINCT FROM $11
    AND status <> 'RELEASED'
    AND (release_operation_id IS NULL OR release_operation_id = $8)
`

func (r *PostgresRepository) Update(ctx context.Context, entity *domain.Binding, expected int64) error {
	if entity == nil || expected < 1 || entity.Version <= expected {
		return fmt.Errorf("binding.Update: %w", repository.ErrInvalid)
	}

	tag, err := r.client.Executor(ctx).Exec(
		ctx,
		updateQuery,
		entity.ID,
		expected,
		entity.FileID,
		entity.OwnerService,
		entity.ResourceType,
		entity.ResourceID,
		entity.BindOperationID,
		postgres.OptionalUUID(entity.ReleaseOperationID),
		string(entity.Status),
		entity.Version,
		entity.CreatedAt,
		entity.UpdatedAt,
		postgres.OptionalTime(entity.ReleasedAt),
	)
	if err != nil {
		return repository.Errors.Translate("binding.Update", err)
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("binding.Update: %w", errorsdomain.ErrConflict)
	}
	return nil
}
