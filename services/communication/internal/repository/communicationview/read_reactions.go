package communicationview

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
)

func (r *PostgresRepository) readReactions(
	ctx context.Context,
	conversationID, identityID uuid.UUID,
	ids []uuid.UUID,
	items []readmodel.Message,
	index map[uuid.UUID]int,
) error {
	const query = `
SELECT r.message_id,r.emoji_code,count(*),bool_or(r.identity_id = $2)
FROM public.message_reactions r JOIN public.messages m ON m.id = r.message_id
JOIN public.conversation_participants p ON p.conversation_id = m.conversation_id AND p.identity_id = $2
WHERE m.conversation_id = $1 AND p.status='ACTIVE' AND m.sequence >= p.visible_from_sequence
 AND m.status<>'SOFT_DELETED' AND r.message_id = ANY($3::uuid[])
GROUP BY r.message_id,r.emoji_code
ORDER BY r.message_id,r.emoji_code
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, conversationID, identityID, ids)
	if err != nil {
		return repository.Errors.Translate("communicationview.readReactions", err)
	}

	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		var summary readmodel.ReactionSummary
		err := rows.Scan(&id, &summary.Code, &summary.Count, &summary.ReactedByMe)
		if err != nil {
			return repository.Errors.Translate("communicationview.readReactions", err)
		}

		if i, ok := index[id]; ok {
			items[i].Reactions = append(items[i].Reactions, summary)
		}
	}

	return repository.Errors.Translate("communicationview.readReactions", rows.Err())
}
