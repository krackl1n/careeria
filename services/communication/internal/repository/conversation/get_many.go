package conversation

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
)

func (r *PostgresRepository) GetMany(ctx context.Context, ids []uuid.UUID) ([]*domain.Conversation, error) {
	if len(ids) == 0 {
		return []*domain.Conversation{}, nil
	}

	const query = `
SELECT
    t.id,
    t.type,
    t.context_id,
    t.identity_low,
    t.identity_high,
    t.status,
    t.next_sequence,
    t.version,
    t.created_at,
    t.updated_at,
    c.identity_id,
    c.role,
    c.status,
    c.visible_from_sequence,
    c.joined_at,
    c.removed_at,
    c.archived_at,
    c.is_muted
FROM public.conversations t
LEFT JOIN public.conversation_participants c ON c.conversation_id = t.id
WHERE t.id = ANY($1::uuid[])
ORDER BY t.id, c.identity_id
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, ids)
	if err != nil {
		return nil, repository.Errors.Translate("conversation.GetMany", err)
	}

	defer rows.Close()
	result := make([]*domain.Conversation, 0)
	byID := map[uuid.UUID]*domain.Conversation{}
	for rows.Next() {
		m, c, err := scan(rows)
		if err != nil {
			return nil, repository.Errors.Translate("conversation.scan", err)
		}

		e := byID[m.ID]
		if e == nil {
			e = toDomain(m)
			byID[e.ID] = e
			result = append(result, e)
		}

		appendChild(e, c)
	}

	return result, repository.Errors.Translate("conversation.GetMany", rows.Err())
}
