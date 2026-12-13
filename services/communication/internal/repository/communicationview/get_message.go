package communicationview

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
)

func (r *PostgresRepository) GetMessage(ctx context.Context, conversationID, identityID, messageID uuid.UUID) (readmodel.Message, error) {
	const query = `
SELECT
    m.id,
    m.conversation_id,
    m.sequence,
    m.sender_id,
    m.reply_to_message_id,
    m.content,
    m.status,
    m.version,
    m.created_at,
    m.updated_at,
    m.edited_at,
    m.deleted_at
FROM public.messages m
JOIN public.conversations c ON c.id = m.conversation_id
JOIN public.conversation_participants p ON p.conversation_id = c.id AND p.identity_id = $2
WHERE m.conversation_id = $1 AND c.status IN ('ACTIVE','READ_ONLY') AND p.status='ACTIVE'
 AND m.sequence >= p.visible_from_sequence AND m.id = $3
`
	m, err := scanMessage(r.client.Executor(ctx).QueryRow(ctx, query, conversationID, identityID, messageID))
	if err != nil {
		return readmodel.Message{}, repository.Errors.Translate("communicationview.GetMessage", err)
	}

	items := []readmodel.Message{{Message: toMessage(m)}}
	if err := r.loadDetails(ctx, conversationID, identityID, items); err != nil {
		return readmodel.Message{}, err
	}

	return items[0], nil
}
