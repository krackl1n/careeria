package creationrequest

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/company/internal/repository"
)

func (r *PostgresRepository) GetVerification(ctx context.Context, requestID uuid.UUID) (uuid.UUID, string, error) {
	const query = `
SELECT
    id,
    create_request_hash
FROM public.verification_requests
WHERE create_request_id = $1
`

	var id uuid.UUID
	var hash string
	err := r.client.Executor(ctx).QueryRow(ctx, query, requestID).Scan(&id, &hash)
	if err != nil {
		return uuid.Nil, "", repository.Errors.Translate("creationrequest.GetVerification", err)
	}

	return id, hash, nil
}
