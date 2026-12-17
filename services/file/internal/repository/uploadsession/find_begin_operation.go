package uploadsession

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/file/internal/repository"
)

func (r *PostgresRepository) FindBeginOperation(ctx context.Context, caller string, operationID uuid.UUID) (uuid.UUID, error) {
	const query = `
SELECT id FROM public.upload_sessions
WHERE caller_service = $1 AND begin_operation_id = $2
`
	var id uuid.UUID
	err := r.client.Executor(ctx).QueryRow(ctx, query, caller, operationID).Scan(&id)
	return id, repository.Errors.Translate("uploadsession.FindBeginOperation", err)
}
