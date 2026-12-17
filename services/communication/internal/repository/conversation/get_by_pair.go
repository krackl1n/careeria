package conversation

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
	"github.com/krackl1n/careeria/services/communication/internal/domain/directpair"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
)

func (r *PostgresRepository) GetByPair(ctx context.Context, pair directpair.Pair) (*domain.Conversation, error) {
	const query = `
SELECT id
FROM public.conversations
WHERE type='DIRECT' AND identity_low = $1 AND identity_high = $2
`
	var id uuid.UUID
	if err := r.client.Executor(ctx).QueryRow(ctx, query, pair.Low, pair.High).Scan(&id); err != nil {
		return nil, repository.Errors.Translate("conversation.GetByPair", err)
	}

	return r.GetByID(ctx, id)
}
