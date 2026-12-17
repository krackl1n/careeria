package job

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	errorsdomain "github.com/krackl1n/careeria/services/notification/internal/domain"
	domain "github.com/krackl1n/careeria/services/notification/internal/domain/job"
	"github.com/krackl1n/careeria/services/notification/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) UpdateMany(ctx context.Context, entities []*domain.Job) error {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return repository.ErrTransactionRequired
	}
	if len(entities) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, len(entities))
	versions := make([]int64, len(entities))
	statuses := make([]string, len(entities))
	tokens := make([]pgtype.UUID, len(entities))
	leases := make([]pgtype.Timestamptz, len(entities))
	next := make([]pgtype.Timestamptz, len(entities))
	times := make([]time.Time, len(entities))
	for i, e := range entities {
		if e == nil || e.Version < 2 {
			return repository.ErrInvalid
		}
		ids[i] = e.ID
		versions[i] = e.Version
		statuses[i] = string(e.Status)
		tokens[i] = pgtype.UUID{Bytes: e.LeaseToken, Valid: e.LeaseToken != uuid.Nil}
		leases[i] = pgtype.Timestamptz{Time: e.LeaseUntil, Valid: !e.LeaseUntil.IsZero()}
		next[i] = pgtype.Timestamptz{Time: e.NextAttemptAt, Valid: !e.NextAttemptAt.IsZero()}
		times[i] = e.UpdatedAt
	}
	const query = `
WITH updated AS (
    UPDATE public.delivery_jobs j
    SET
        version = input.version,
        status = input.status,
        lease_token = input.token,
        lease_until = input.lease,
        next_attempt_at = input.next,
        updated_at = input.at
    FROM UNNEST(
        $1::uuid[], $2::bigint[], $3::text[], $4::uuid[],
        $5::timestamptz[], $6::timestamptz[], $7::timestamptz[]
    ) AS input(id, version, status, token, lease, next, at)
    WHERE j.id = input.id
        AND j.version = input.version - 1
    RETURNING j.id
)
SELECT count(*) FROM updated
`
	var count int
	err := r.client.Executor(ctx).QueryRow(ctx, query, ids, versions, statuses, tokens, leases, next, times).Scan(&count)
	if err != nil {
		return repository.Errors.Translate("save notification jobs", err)
	}
	if count != len(entities) {
		return fmt.Errorf("save notification jobs: %w", errorsdomain.ErrConflict)
	}
	return nil
}
