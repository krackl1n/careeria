package creationrequest

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/repository"
)

func (r *PostgresRepository) GetConversation(ctx context.Context, requestID uuid.UUID) (uuid.UUID, string, error) {
	const query = `
SELECT conversation_id, request_hash FROM public.conversation_creation_requests WHERE request_id = $1
UNION ALL
SELECT id, create_request_hash FROM public.conversations
WHERE create_request_id = $1 AND NOT EXISTS (SELECT 1 FROM public.conversation_creation_requests WHERE request_id = $1)
`
	var id uuid.UUID
	var hash string
	err := r.client.Executor(ctx).QueryRow(ctx, query, requestID).Scan(&id, &hash)
	return id, hash, repository.Errors.Translate("creationrequest.GetConversation", err)
}
