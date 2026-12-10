package outbox

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	"github.com/krackl1n/careeria/services/company/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) CreateMany(
	ctx context.Context,
	ids, eventIDs, aggregateIDs []uuid.UUID,
	aggregateType, eventType string,
	versions []int64,
	payloads [][]byte,
	now time.Time,
) error {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return fmt.Errorf("save batch: %w", repository.ErrTransactionRequired)
	}

	if len(ids) != len(eventIDs) || len(ids) != len(aggregateIDs) || len(ids) != len(versions) || len(ids) != len(payloads) {
		return fmt.Errorf("save event batch: %w", repository.ErrInvalid)
	}

	if len(ids) == 0 {
		return nil
	}

	const query = `
INSERT INTO public.outbox_messages (
 id,event_id,aggregate_id,aggregate_version,payload,aggregate_type,event_type,partition_key,occurred_at,created_at,updated_at
)
SELECT
    input.id,
    input.event_id,
    input.aggregate_id,
    input.version,
    input.payload,
    $6,
    $7,
    input.aggregate_id::text,
    $8,
    $8,
    $8
FROM UNNEST($1::uuid[],$2::uuid[],$3::uuid[],$4::bigint[],$5::jsonb[]) AS input(id,event_id,aggregate_id,version,payload)
`
	_, err := r.client.Executor(ctx).Exec(ctx, query, ids, eventIDs, aggregateIDs, versions, payloads, aggregateType, eventType, now)
	return repository.Errors.Translate("save event batch", err)
}
