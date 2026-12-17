package readreceipt

import (
	"context"
	"fmt"

	pgx "github.com/jackc/pgx/v5"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain/readreceipt"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) Save(ctx context.Context, e *domain.ReadReceipt) (bool, error) {
	if tx, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok || tx == nil {
		return false, fmt.Errorf("readreceipt.Save: %w", repository.ErrTransactionRequired)
	}

	if e == nil || e.LastReadSequence < 0 {
		return false, fmt.Errorf("readreceipt.Save: %w", repository.ErrInvalid)
	}

	var sequence *int64
	if e.LastReadSequence > 0 {
		sequence = &e.LastReadSequence
	}

	const query = `
INSERT INTO public.conversation_read_receipts (conversation_id,identity_id,last_read_sequence,updated_at)
VALUES ($1,$2,$3,$4)
ON CONFLICT (conversation_id,identity_id) DO UPDATE
SET last_read_sequence = EXCLUDED.last_read_sequence, updated_at = EXCLUDED.updated_at
WHERE COALESCE(conversation_read_receipts.last_read_sequence,0)<EXCLUDED.last_read_sequence
 AND conversation_read_receipts.updated_at<=EXCLUDED.updated_at
`
	tag, err := r.client.Executor(ctx).Exec(ctx, query, e.ConversationID, e.IdentityID, sequence, e.UpdatedAt)
	return tag.RowsAffected() == 1, repository.Errors.Translate("readreceipt.Save", err)
}
