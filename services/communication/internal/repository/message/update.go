package message

import (
	"context"
	"fmt"

	pgx "github.com/jackc/pgx/v5"

	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/communication/internal/domain"
	domain "github.com/krackl1n/careeria/services/communication/internal/domain/message"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) Update(ctx context.Context, e *domain.Message, expected int64) error {
	if tx, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok || tx == nil {
		return fmt.Errorf("message.Update: %w", repository.ErrTransactionRequired)
	}

	if e == nil || expected < 1 || e.Version <= expected {
		return fmt.Errorf("message.Update: %w", repository.ErrInvalid)
	}

	var content *string
	if e.Status != domain.SoftDeleted {
		content = &e.Content
	}

	const query = `
UPDATE public.messages
SET
    content = $6,
    status = $7,
    version = $8,
    updated_at = $10,
    edited_at = $11,
    deleted_at = $12
WHERE id = $1 AND version = $13
    AND conversation_id IS NOT DISTINCT FROM $2
    AND sequence IS NOT DISTINCT FROM $3
    AND sender_id IS NOT DISTINCT FROM $4
    AND reply_to_message_id IS NOT DISTINCT FROM $5
    AND created_at IS NOT DISTINCT FROM $9
    AND updated_at <= $10
    AND status <> 'SOFT_DELETED'
`
	tag, err := r.client.Executor(ctx).Exec(
		ctx,
		query,
		e.ID,
		e.ConversationID,
		e.Sequence,
		e.SenderID,
		postgres.OptionalUUID(e.ReplyToMessageID),
		content,
		string(e.Status),
		e.Version,
		e.CreatedAt,
		e.UpdatedAt,
		postgres.OptionalTime(e.EditedAt),
		postgres.OptionalTime(e.DeletedAt),
		expected,
	)
	if err != nil {
		return repository.Errors.Translate("message.Update", err)
	}

	if tag.RowsAffected() != 1 {
		return fmt.Errorf("message.Update: %w", errorsdomain.ErrConflict)
	}

	return r.saveChildren(ctx, e)
}
