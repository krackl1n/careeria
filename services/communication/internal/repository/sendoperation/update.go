package sendoperation

import (
	"context"
	"fmt"

	pgx "github.com/jackc/pgx/v5"

	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/communication/internal/domain"
	domain "github.com/krackl1n/careeria/services/communication/internal/domain/sendoperation"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) Update(ctx context.Context, e *domain.Operation, expected int64) error {
	if tx, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok || tx == nil {
		return fmt.Errorf("sendoperation.Update: %w", repository.ErrTransactionRequired)
	}

	if e == nil || expected < 1 || e.Version <= expected {
		return fmt.Errorf("sendoperation.Update: %w", repository.ErrInvalid)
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
UPDATE public.message_send_operations
SET
    content = $6,
    status = $8,
    failure_code = $9,
    message_sequence = $10,
    version = $11,
    updated_at = $13
WHERE id = $1 AND version = $14
    AND conversation_id IS NOT DISTINCT FROM $2
    AND sender_id IS NOT DISTINCT FROM $3
    AND message_id IS NOT DISTINCT FROM $4
    AND request_hash IS NOT DISTINCT FROM $5
    AND reply_to_message_id IS NOT DISTINCT FROM $7
    AND created_at IS NOT DISTINCT FROM $12
    AND updated_at <= $13
`
	tag, err := r.client.Executor(ctx).Exec(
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
		expected,
	)
	if err != nil {
		return repository.Errors.Translate("sendoperation.Update", err)
	}

	if tag.RowsAffected() != 1 {
		return fmt.Errorf("sendoperation.Update: %w", errorsdomain.ErrConflict)
	}

	return r.saveChildren(ctx, e)
}
