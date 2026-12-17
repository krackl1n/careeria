package binding

import (
	"context"
	"fmt"

	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/file/internal/domain/binding"
	"github.com/krackl1n/careeria/services/file/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, entity *domain.Binding) error {
	if entity == nil || entity.Version != 1 {
		return fmt.Errorf("binding.Create: %w", repository.ErrInvalid)
	}

	const query = `
INSERT INTO public.file_bindings (
    id,
    file_id,
    owner_service,
    resource_type,
    resource_id,
    bind_operation_id,
    release_operation_id,
    status,
    version,
    created_at,
    updated_at,
    released_at
)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8,
    $9,
    $10,
    $11,
    $12
)
`
	_, err := r.client.Executor(ctx).Exec(
		ctx,
		query,
		entity.ID,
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
	return repository.Errors.Translate("binding.Create", err)
}
