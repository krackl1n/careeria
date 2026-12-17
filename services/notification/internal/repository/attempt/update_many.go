package attempt

import (
	"context"
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"

	errorsdomain "github.com/krackl1n/careeria/services/notification/internal/domain"
	domain "github.com/krackl1n/careeria/services/notification/internal/domain/attempt"
	"github.com/krackl1n/careeria/services/notification/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) UpdateMany(ctx context.Context, entities []*domain.Attempt) error {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return repository.ErrTransactionRequired
	}
	if len(entities) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, len(entities))
	statuses := make([]string, len(entities))
	classes := make([]string, len(entities))
	times := make([]time.Time, len(entities))
	for i, e := range entities {
		if e == nil {
			return repository.ErrInvalid
		}
		ids[i] = e.ID
		statuses[i] = string(e.Status)
		classes[i] = e.ErrorClass
		times[i] = e.FinishedAt
	}
	const query = `
WITH updated AS (
    UPDATE public.delivery_attempts a
    SET
        status = input.status,
        error_class = NULLIF(input.class, ''),
        finished_at = input.at
    FROM UNNEST($1::uuid[], $2::text[], $3::text[], $4::timestamptz[])
        AS input(id, status, class, at)
    WHERE a.id = input.id
        AND a.status = 'STARTED'
        AND a.finished_at IS NULL
    RETURNING a.id
)
SELECT count(*) FROM updated
`
	var count int
	err := r.client.Executor(ctx).QueryRow(ctx, query, ids, statuses, classes, times).Scan(&count)
	if err != nil {
		return repository.Errors.Translate("save recovered attempts", err)
	}
	if count != len(entities) {
		return errorsdomain.ErrConflict
	}
	return nil
}
