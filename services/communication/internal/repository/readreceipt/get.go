package readreceipt

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain/readreceipt"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
)

func (r *PostgresRepository) Get(ctx context.Context, conversationID, identityID uuid.UUID) (*domain.ReadReceipt, error) {
	const query = `
SELECT conversation_id,identity_id,last_read_sequence,updated_at
FROM public.conversation_read_receipts
WHERE conversation_id = $1 AND identity_id = $2
`
	m, err := scan(r.client.Executor(ctx).QueryRow(ctx, query, conversationID, identityID))
	if err != nil {
		return nil, repository.Errors.Translate("readreceipt.Get", err)
	}

	return toDomain(m), nil
}
