package message

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/communication/internal/domain/message"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) Create(ctx context.Context, e *domain.Message, operationID uuid.UUID) error {
	if tx, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok || tx == nil {
		return fmt.Errorf("message.Create: %w", repository.ErrTransactionRequired)
	}

	if e == nil || e.Version != 1 {
		return fmt.Errorf("message.Create: %w", repository.ErrInvalid)
	}

	var content *string
	if e.Status != domain.SoftDeleted {
		content = &e.Content
	}

	const query = `
INSERT INTO public.messages (
    id,
    conversation_id,
    sequence,
    sender_id,
    reply_to_message_id,
    content,
    status,
    version,
    created_at,
    updated_at,
    edited_at,
    deleted_at,
    operation_id
) VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8,
    $9,
    $10,
    $11,
    $12,
    $13
)
`
	_, err := r.client.Executor(ctx).Exec(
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
		operationID,
	)
	if err != nil {
		return repository.Errors.Translate("message.Create", err)
	}

	return r.saveChildren(ctx, e)
}
