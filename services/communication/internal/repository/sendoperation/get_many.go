package sendoperation

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
)

func (r *PostgresRepository) GetMany(ctx context.Context, ids []uuid.UUID) ([]*domain.Operation, error) {
	if len(ids) == 0 {
		return []*domain.Operation{}, nil
	}

	const query = `
SELECT
    t.id,
    t.conversation_id,
    t.sender_id,
    t.message_id,
    t.request_hash,
    t.content,
    t.reply_to_message_id,
    t.status,
    t.failure_code,
    t.message_sequence,
    t.version,
    t.created_at,
    t.updated_at,
    c.attachment_id,
    c.file_id,
    c.bind_operation_id,
    c.release_operation_id,
    c.status,
    c.binding_id,
    c.file_name,
    c.size_bytes,
    c.mime_type,
    c.confirmed_at
FROM public.message_send_operations t
LEFT JOIN public.send_operation_reservations c ON c.operation_id = t.id
WHERE t.id = ANY($1::uuid[])
ORDER BY t.id, c.position
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, ids)
	if err != nil {
		return nil, repository.Errors.Translate("sendoperation.GetMany", err)
	}

	defer rows.Close()
	result := make([]*domain.Operation, 0)
	byID := map[uuid.UUID]*domain.Operation{}
	for rows.Next() {
		m, c, err := scan(rows)
		if err != nil {
			return nil, repository.Errors.Translate("sendoperation.scan", err)
		}

		e := byID[m.ID]
		if e == nil {
			e = toDomain(m)
			byID[e.ID] = e
			result = append(result, e)
		}

		appendChild(e, c)
	}

	return result, repository.Errors.Translate("sendoperation.GetMany", rows.Err())
}
