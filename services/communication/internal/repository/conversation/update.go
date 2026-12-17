package conversation

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/communication/internal/domain"
	domain "github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) Update(ctx context.Context, e *domain.Conversation, expected int64) error {
	if tx, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok || tx == nil {
		return fmt.Errorf("conversation.Update: %w", repository.ErrTransactionRequired)
	}

	if e == nil || expected < 1 || e.Version <= expected {
		return fmt.Errorf("conversation.Update: %w", repository.ErrInvalid)
	}

	if err := validate(e); err != nil {
		return err
	}

	ids := make([]uuid.UUID, len(e.Participants))
	for i, p := range e.Participants {
		ids[i] = p.IdentityID
	}

	var low, high *uuid.UUID
	if e.DirectPair != nil {
		low = &e.DirectPair.Low
		high = &e.DirectPair.High
	}

	const query = `
UPDATE public.conversations
SET
    status = $6,
    next_sequence = $7,
    version = $8,
    updated_at = $10
WHERE id = $1 AND version = $11
    AND type IS NOT DISTINCT FROM $2
    AND context_id IS NOT DISTINCT FROM $3
    AND identity_low IS NOT DISTINCT FROM $4
    AND identity_high IS NOT DISTINCT FROM $5
    AND created_at IS NOT DISTINCT FROM $9
    AND updated_at <= $10
    AND next_sequence <= $7
    AND NOT EXISTS (SELECT 1
FROM public.conversation_participants p
WHERE p.conversation_id = $1 AND NOT(p.identity_id = ANY($12::uuid[])))
`
	tag, err := r.client.Executor(ctx).Exec(
		ctx,
		query,
		e.ID,
		string(e.Type),
		postgres.OptionalUUID(e.ContextID),
		low,
		high,
		string(e.Status),
		e.NextSequence,
		e.Version,
		e.CreatedAt,
		e.UpdatedAt,
		expected,
		ids,
	)
	if err != nil {
		return repository.Errors.Translate("conversation.Update", err)
	}

	if tag.RowsAffected() != 1 {
		return fmt.Errorf("conversation.Update: %w", errorsdomain.ErrConflict)
	}

	return r.saveChildren(ctx, e)
}
