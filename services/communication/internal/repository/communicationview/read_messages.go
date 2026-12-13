package communicationview

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/postgres"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
)

func (r *PostgresRepository) listMessages(ctx context.Context, conversationID, identityID uuid.UUID, before, after int64, limit int, rootID uuid.UUID) (readmodel.MessagePage, error) {
	if limit < 1 || limit > 100 || before < 0 || after < 0 || (before > 0 && after > 0) {
		return readmodel.MessagePage{}, fmt.Errorf("communicationview.ListMessages: %w", repository.ErrInvalid)
	}

	const forward = `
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
 AND m.sequence >= p.visible_from_sequence
 AND m.sequence > $3 AND ($5::uuid IS NULL OR m.reply_to_message_id = $5)
ORDER BY m.sequence ASC
LIMIT $4
`
	const backward = `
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
 AND m.sequence >= p.visible_from_sequence
 AND ($3::bigint=0 OR m.sequence < $3) AND ($5::uuid IS NULL OR m.reply_to_message_id = $5)
ORDER BY m.sequence DESC
LIMIT $4
`
	query, boundary := backward, before
	if after > 0 || rootID != uuid.Nil {
		query, boundary = forward, after
	}

	rows, err := r.client.Executor(ctx).Query(ctx, query, conversationID, identityID, boundary, limit+1, postgres.OptionalUUID(rootID))
	if err != nil {
		return readmodel.MessagePage{}, repository.Errors.Translate("communicationview.ListMessages", err)
	}

	items := make([]readmodel.Message, 0, limit+1)
	for rows.Next() {
		m, err := scanMessage(rows)
		if err != nil {
			rows.Close()
			return readmodel.MessagePage{}, repository.Errors.Translate("communicationview.scanMessage", err)
		}

		items = append(items, readmodel.Message{Message: toMessage(m)})
	}

	rows.Close()
	if err := rows.Err(); err != nil {
		return readmodel.MessagePage{}, repository.Errors.Translate("communicationview.ListMessages", err)
	}

	more := len(items) > limit
	if more {
		items = items[:limit]
	}

	page := readmodel.MessagePage{Messages: items}
	if query == backward {
		for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
			items[i], items[j] = items[j], items[i]
		}

		if more {
			page.NextBeforeSequence = items[0].Message.Sequence
		}
	} else if more {
		page.NextAfterSequence = items[len(items)-1].Message.Sequence
	}

	if err := r.loadDetails(ctx, conversationID, identityID, items); err != nil {
		return readmodel.MessagePage{}, err
	}

	return page, nil
}
