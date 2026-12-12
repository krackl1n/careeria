package binding

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/file/internal/repository"
)

func (r *PostgresRepository) FindBindOperation(ctx context.Context, caller string, operationID uuid.UUID) (uuid.UUID, error) {
	const query = `
SELECT id FROM public.file_bindings
WHERE owner_service = $1 AND bind_operation_id = $2
`
	var id uuid.UUID
	err := r.client.Executor(ctx).QueryRow(ctx, query, caller, operationID).Scan(&id)
	return id, repository.Errors.Translate("binding.FindBindOperation", err)
}
