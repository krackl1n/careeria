package communicationview

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	conversationdomain "github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
	"github.com/krackl1n/careeria/services/communication/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
)

func (r *PostgresRepository) ListConversations(
	ctx context.Context,
	identityID uuid.UUID,
	includeArchived bool,
	limit int,
	cursor *readmodel.ConversationCursor,
) (readmodel.ConversationPage, error) {
	if limit < 1 || limit > 100 {
		return readmodel.ConversationPage{}, fmt.Errorf("communicationview.ListConversations: %w", repository.ErrInvalid)
	}

	var at *time.Time
	var id *uuid.UUID
	if cursor != nil {
		if cursor.ID == uuid.Nil || cursor.UpdatedAt.IsZero() {
			return readmodel.ConversationPage{}, fmt.Errorf("conversation cursor: %w", repository.ErrInvalid)
		}

		at = &cursor.UpdatedAt
		id = &cursor.ID
	}

	const query = `
SELECT c.id,c.type,c.context_id,c.status,c.version,c.next_sequence-1,p.visible_from_sequence,
 COALESCE(r.last_read_sequence,0),p.archived_at,c.created_at,c.updated_at
FROM public.conversation_participants p
JOIN public.conversations c ON c.id = p.conversation_id
LEFT JOIN public.conversation_read_receipts r ON r.conversation_id = p.conversation_id AND r.identity_id = p.identity_id
WHERE p.identity_id = $1 AND p.status='ACTIVE' AND c.status IN ('ACTIVE','READ_ONLY')
 AND ($2 OR p.archived_at IS NULL)
 AND ($3::timestamptz IS NULL OR (c.updated_at,c.id)<($3,$4::uuid))
ORDER BY c.updated_at DESC,c.id DESC
LIMIT $5
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, identityID, includeArchived, at, id, limit+1)
	if err != nil {
		return readmodel.ConversationPage{}, repository.Errors.Translate("communicationview.ListConversations", err)
	}

	defer rows.Close()
	page := readmodel.ConversationPage{Conversations: make([]readmodel.ConversationSummary, 0, limit+1)}
	for rows.Next() {
		var item readmodel.ConversationSummary
		var kind, status string
		var contextID pgtype.UUID
		var archived pgtype.Timestamptz
		if err := rows.Scan(
			&item.ID,
			&kind,
			&contextID,
			&status,
			&item.Version,
			&item.LastMessageSequence,
			&item.VisibleFromSequence,
			&item.LastReadSequence,
			&archived,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return readmodel.ConversationPage{}, repository.Errors.Translate("communicationview.ListConversations", err)
		}

		item.Type = conversationdomain.Type(kind)
		item.Status = conversationdomain.Status(status)
		item.ContextID = uuid.UUID(contextID.Bytes)
		item.ArchivedAt = archived.Time.UTC()
		item.CreatedAt = item.CreatedAt.UTC()
		item.UpdatedAt = item.UpdatedAt.UTC()
		page.Conversations = append(page.Conversations, item)
	}

	if err := rows.Err(); err != nil {
		return readmodel.ConversationPage{}, repository.Errors.Translate("communicationview.ListConversations", err)
	}

	if len(page.Conversations) > limit {
		page.Conversations = page.Conversations[:limit]
		last := page.Conversations[limit-1]
		page.Next = &readmodel.ConversationCursor{UpdatedAt: last.UpdatedAt, ID: last.ID}
	}

	return page, nil
}
