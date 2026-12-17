package binding

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/file/internal/repository"
)

func (r *PostgresRepository) FindResource(ctx context.Context, fileID uuid.UUID, ownerService, resourceType string, resourceID uuid.UUID) (uuid.UUID, error) {
	const query = `
SELECT id
FROM public.file_bindings
WHERE file_id = $1 AND owner_service = $2 AND resource_type = $3 AND resource_id = $4
`
	var id uuid.UUID
	err := r.client.Executor(ctx).QueryRow(ctx, query, fileID, ownerService, resourceType, resourceID).Scan(&id)
	return id, repository.Errors.Translate("binding.FindResource", err)
}
