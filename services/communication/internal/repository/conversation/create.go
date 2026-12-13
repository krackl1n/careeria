package conversation

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	"github.com/krackl1n/careeria/postgres"
	domain "github.com/krackl1n/careeria/services/communication/internal/domain/conversation"
	"github.com/krackl1n/careeria/services/communication/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) Create(ctx context.Context, e *domain.Conversation, requestID uuid.UUID, requestHash string) error {
	if tx, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok || tx == nil {
		return fmt.Errorf("conversation.Create: %w", repository.ErrTransactionRequired)
	}

	if e == nil || e.Version != 1 {
		return fmt.Errorf("conversation.Create: %w", repository.ErrInvalid)
	}

	if err := validate(e); err != nil {
		return err
	}

	var low, high *uuid.UUID
	if e.DirectPair != nil {
		low = &e.DirectPair.Low
		high = &e.DirectPair.High
	}

	const query = `
INSERT INTO public.conversations (
    id,
    type,
    context_id,
    identity_low,
    identity_high,
    status,
    next_sequence,
    version,
    created_at,
    updated_at,
    create_request_id,
    create_request_hash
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
    $12
)
`
	_, err := r.client.Executor(ctx).Exec(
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
		requestID,
		requestHash,
	)
	if err != nil {
		return repository.Errors.Translate("conversation.Create", err)
	}

	return r.saveChildren(ctx, e)
}
