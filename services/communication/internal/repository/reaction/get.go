package reaction

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain/reaction"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
)

func (r *PostgresRepository) Get(ctx context.Context, messageID, identityID uuid.UUID, code string) (*domain.Reaction, error) {
	const query = `SELECT message_id,identity_id,emoji_code,created_at FROM public.message_reactions WHERE message_id=$1 AND identity_id=$2 AND emoji_code=$3`
	var result domain.Reaction
	err := r.client.Executor(ctx).QueryRow(ctx, query, messageID, identityID, code).Scan(&result.MessageID, &result.IdentityID, &result.Code, &result.CreatedAt)
	if err != nil {
		return nil, repository.Errors.Translate("reaction.Get", err)
	}
	result.CreatedAt = result.CreatedAt.UTC()
	return &result, nil
}
