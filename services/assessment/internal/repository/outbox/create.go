package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) Create(
	ctx context.Context,
	id, eventID, aggregateID uuid.UUID,
	aggregateType, eventType string,
	aggregateVersion int64,
	payload []byte,
	occurredAt time.Time,
) error {
	if err := repository.RequireTransaction(ctx, "outbox.Create"); err != nil {
		return err
	}

	if id == uuid.Nil || eventID == uuid.Nil || aggregateID == uuid.Nil || !json.Valid(payload) || aggregateVersion < 1 || occurredAt.IsZero() {
		return fmt.Errorf("outbox.Create: %w", repository.ErrInvalid)
	}

	const query = `
INSERT INTO public.outbox_messages (
    id,
    event_id,
    aggregate_type,
    aggregate_id,
    aggregate_version,
    event_type,
    payload,
    partition_key,
    occurred_at,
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
    $4::uuid::text,
    $8,
    $8,
    $8
)
`

	_, err := r.client.Executor(ctx).Exec(
		ctx,
		query,
		id,
		eventID,
		aggregateType,
		aggregateID,
		aggregateVersion,
		eventType,
		payload,
		occurredAt,
	)

	return repository.Errors.Translate("outbox.Create", err)
}
