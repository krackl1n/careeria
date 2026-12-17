package reaction

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	"github.com/krackl1n/careeria/services/communication/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) Delete(ctx context.Context, messageID, identityID uuid.UUID, code string) (bool, error) {
	if tx, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok || tx == nil {
		return false, fmt.Errorf("reaction.Delete: %w", repository.ErrTransactionRequired)
	}
	const query = `
DELETE
FROM public.message_reactions
WHERE message_id = $1 AND identity_id = $2 AND emoji_code = $3
`
	tag, err := r.client.Executor(ctx).Exec(ctx, query, messageID, identityID, code)
	return tag.RowsAffected() == 1, repository.Errors.Translate("reaction.Delete", err)
}
