package reaction

import (
	"context"
	"fmt"

	pgx "github.com/jackc/pgx/v5"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain/reaction"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) Create(ctx context.Context, e *domain.Reaction) (bool, error) {
	if tx, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok || tx == nil {
		return false, fmt.Errorf("reaction.Create: %w", repository.ErrTransactionRequired)
	}
	if e == nil {
		return false, fmt.Errorf("reaction.Create: %w", repository.ErrInvalid)
	}
	const query = `
INSERT INTO public.message_reactions (message_id,identity_id,emoji_code,created_at)
VALUES ($1,$2,$3,$4) ON CONFLICT (message_id,identity_id,emoji_code) DO NOTHING
`
	tag, err := r.client.Executor(ctx).Exec(ctx, query, e.MessageID, e.IdentityID, e.Code, e.CreatedAt)
	return tag.RowsAffected() == 1, repository.Errors.Translate("reaction.Create", err)
}
