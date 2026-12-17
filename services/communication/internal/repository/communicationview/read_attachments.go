package communicationview

import (
	"context"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/communication/internal/domain/attachment"
	messagedomain "github.com/krackl1n/careeria/services/communication/internal/domain/message"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
)

func (r *PostgresRepository) readAttachments(
	ctx context.Context,
	conversationID, identityID uuid.UUID,
	ids []uuid.UUID,
	items []readmodel.Message,
	index map[uuid.UUID]int,
) error {
	const query = `
SELECT a.id,a.message_id,a.file_id,a.binding_id,a.bind_operation_id,a.release_operation_id,a.file_name,a.size_bytes,a.mime_type,a.created_at
FROM public.message_attachments a JOIN public.messages m ON m.id = a.message_id
JOIN public.conversation_participants p ON p.conversation_id = m.conversation_id AND p.identity_id = $2
WHERE m.conversation_id = $1 AND p.status='ACTIVE' AND m.sequence >= p.visible_from_sequence
 AND m.status<>'SOFT_DELETED' AND a.message_id = ANY($3::uuid[])
ORDER BY a.message_id,a.id
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, conversationID, identityID, ids)
	if err != nil {
		return repository.Errors.Translate("communicationview.readAttachments", err)
	}

	defer rows.Close()
	for rows.Next() {
		var a attachment.Attachment
		if err := rows.Scan(
			&a.ID,
			&a.MessageID,
			&a.FileID,
			&a.BindingID,
			&a.BindOperationID,
			&a.ReleaseOperationID,
			&a.FileName,
			&a.SizeBytes,
			&a.MIMEType,
			&a.CreatedAt,
		); err != nil {
			return repository.Errors.Translate("communicationview.readAttachments", err)
		}

		if i, ok := index[a.MessageID]; ok && items[i].Message.Status != messagedomain.SoftDeleted {
			a.CreatedAt = a.CreatedAt.UTC()
			items[i].Message.Attachments = append(items[i].Message.Attachments, a)
		}
	}

	return repository.Errors.Translate("communicationview.readAttachments", rows.Err())
}
