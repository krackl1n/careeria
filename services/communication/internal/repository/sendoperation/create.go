package sendoperation

import (
	"context"
	"fmt"

	pgx "github.com/jackc/pgx/v5"

	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) Create(ctx context.Context, e *domain.Operation) error {
	if tx, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok || tx == nil {
		return fmt.Errorf("sendoperation.Create: %w", repository.ErrTransactionRequired)
	}

	if e == nil || e.Version != 1 {
		return fmt.Errorf("sendoperation.Create: %w", repository.ErrInvalid)
	}

	var content *string
	if e.Status == domain.Preparing || e.Status == domain.Ready {
		content = &e.Content
	}

	var sequence *int64
	if e.MessageSequence > 0 {
		sequence = &e.MessageSequence
	}

	const query = `
INSERT INTO public.message_send_operations (
    id,
    conversation_id,
    sender_id,
    message_id,
    request_hash,
    content,
    reply_to_message_id,
    status,
    failure_code,
    message_sequence,
    version,
    created_at,
    updated_at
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
		e.SenderID,
		e.MessageID,
		e.RequestHash,
		content,
		postgres.OptionalUUID(e.ReplyToMessageID),
		string(e.Status),
		optionalText(e.FailureCode),
		sequence,
		e.Version,
		e.CreatedAt,
		e.UpdatedAt,
	)
	if err != nil {
		return repository.Errors.Translate("sendoperation.Create", err)
	}

	return r.saveChildren(ctx, e)
}
