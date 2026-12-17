package conversation

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) Lock(ctx context.Context, id uuid.UUID) (*domain.Conversation, error) {
	if tx, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok || tx == nil {
		return nil, fmt.Errorf("conversation.Lock: %w", repository.ErrTransactionRequired)
	}

	const query = `
SELECT id
FROM public.conversations
WHERE id = $1
FOR UPDATE
`
	var locked uuid.UUID
	if err := r.client.Executor(ctx).QueryRow(ctx, query, id).Scan(&locked); err != nil {
		return nil, repository.Errors.Translate("conversation.Lock", err)
	}

	return r.GetByID(ctx, id)
}
