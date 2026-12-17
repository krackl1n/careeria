package message

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain/message"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
)

func (r *PostgresRepository) GetMany(ctx context.Context, ids []uuid.UUID) ([]*domain.Message, error) {
	if len(ids) == 0 {
		return []*domain.Message{}, nil
	}

	const query = `
SELECT
    t.id,
    t.conversation_id,
    t.sequence,
    t.sender_id,
    t.reply_to_message_id,
    t.content,
    t.status,
    t.version,
    t.created_at,
    t.updated_at,
    t.edited_at,
    t.deleted_at,
    c.id,
    c.file_id,
    c.binding_id,
    c.bind_operation_id,
    c.release_operation_id,
    c.file_name,
    c.size_bytes,
    c.mime_type,
    c.created_at
FROM public.messages t
LEFT JOIN public.message_attachments c ON c.message_id = t.id
WHERE t.id = ANY($1::uuid[])
ORDER BY t.id, c.id
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, ids)
	if err != nil {
		return nil, repository.Errors.Translate("message.GetMany", err)
	}

	defer rows.Close()
	result := make([]*domain.Message, 0)
	byID := map[uuid.UUID]*domain.Message{}
	for rows.Next() {
		m, c, err := scan(rows)
		if err != nil {
			return nil, repository.Errors.Translate("message.scan", err)
		}

		e := byID[m.ID]
		if e == nil {
			e = toDomain(m)
			byID[e.ID] = e
			result = append(result, e)
		}

		appendChild(e, c)
	}

	return result, repository.Errors.Translate("message.GetMany", rows.Err())
}
