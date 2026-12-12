package check

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/file/internal/repository"
)

func (r *PostgresRepository) FindCheckOperation(ctx context.Context, operationID uuid.UUID) (uuid.UUID, error) {
	const query = `
SELECT id FROM public.file_checks
WHERE operation_id = $1
`
	var id uuid.UUID
	err := r.client.Executor(ctx).QueryRow(ctx, query, operationID).Scan(&id)
	return id, repository.Errors.Translate("check.FindCheckOperation", err)
}
