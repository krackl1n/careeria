package job

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/notification/internal/repository"
)

func (r *PostgresRepository) CreationReceipt(ctx context.Context, requestID uuid.UUID) (uuid.UUID, string, error) {
	const query = `
SELECT id, create_request_hash
FROM public.delivery_jobs
WHERE create_request_id = $1
`
	var id uuid.UUID
	var hash string
	err := r.client.Executor(ctx).QueryRow(ctx, query, requestID).Scan(&id, &hash)
	if err != nil {
		return uuid.Nil, "", repository.Errors.Translate("read notification creation receipt", err)
	}
	return id, hash, nil
}
