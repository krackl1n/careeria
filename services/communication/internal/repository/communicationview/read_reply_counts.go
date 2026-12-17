package communicationview

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
)

func (r *PostgresRepository) readReplyCounts(
	ctx context.Context,
	conversationID, identityID uuid.UUID,
	ids []uuid.UUID,
	items []readmodel.Message,
	index map[uuid.UUID]int,
) error {
	const query = `
SELECT m.reply_to_message_id,count(*)
FROM public.messages m
JOIN public.conversation_participants p ON p.conversation_id = m.conversation_id AND p.identity_id = $2
WHERE m.conversation_id = $1 AND p.status='ACTIVE' AND m.sequence >= p.visible_from_sequence
 AND m.reply_to_message_id = ANY($3::uuid[])
GROUP BY m.reply_to_message_id
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, conversationID, identityID, ids)
	if err != nil {
		return repository.Errors.Translate("communicationview.readReplyCounts", err)
	}

	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		var count int64
		err := rows.Scan(&id, &count)
		if err != nil {
			return repository.Errors.Translate("communicationview.readReplyCounts", err)
		}

		if i, ok := index[id]; ok {
			items[i].ThreadReplyCount = count
		}
	}

	return repository.Errors.Translate("communicationview.readReplyCounts", rows.Err())
}
