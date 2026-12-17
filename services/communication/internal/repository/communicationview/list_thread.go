package communicationview

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
)

func (r *PostgresRepository) ListThread(ctx context.Context, conversationID, identityID, rootID uuid.UUID, after int64, limit int) (readmodel.ThreadPage, error) {
	const query = `
SELECT m.id
FROM public.messages m
JOIN public.conversations c ON c.id = m.conversation_id
JOIN public.conversation_participants p ON p.conversation_id = c.id AND p.identity_id = $2
WHERE m.conversation_id = $1 AND c.status IN ('ACTIVE','READ_ONLY') AND p.status='ACTIVE'
 AND m.sequence >= p.visible_from_sequence AND m.id = $3
`
	var id uuid.UUID
	if err := r.client.Executor(ctx).QueryRow(ctx, query, conversationID, identityID, rootID).Scan(&id); err != nil {
		return readmodel.ThreadPage{}, repository.Errors.Translate("communicationview.ListThread", err)
	}

	page, err := r.listMessages(ctx, conversationID, identityID, 0, after, limit, rootID)
	return readmodel.ThreadPage{RootID: rootID, Messages: page.Messages, NextAfterSequence: page.NextAfterSequence}, err
}
