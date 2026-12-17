package cleanup

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	pgx "github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	errorsdomain "github.com/krackl1n/careeria/services/file/internal/domain"
	domain "github.com/krackl1n/careeria/services/file/internal/domain/cleanup"
	"github.com/krackl1n/careeria/services/file/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) SaveClaims(ctx context.Context, entities []*domain.Job) error {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return fmt.Errorf("cleanup.SaveClaims: %w", repository.ErrTransactionRequired)
	}
	if len(entities) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, len(entities))
	versions := make([]int64, len(entities))
	states := make([]string, len(entities))
	attempts := make([]int, len(entities))
	tokens := make([]pgtype.UUID, len(entities))
	leases := make([]pgtype.Timestamptz, len(entities))
	next := make([]pgtype.Timestamptz, len(entities))
	codes := make([]pgtype.Text, len(entities))
	times := make([]time.Time, len(entities))
	seen := make(map[uuid.UUID]bool, len(entities))
	for i, e := range entities {
		if e == nil || e.Version < 2 || seen[e.ID] {
			return fmt.Errorf("cleanup.SaveClaims: %w", repository.ErrInvalid)
		}
		seen[e.ID] = true
		ids[i] = e.ID
		versions[i] = e.Version
		states[i] = string(e.State)
		attempts[i] = e.Attempts
		tokens[i] = pgtype.UUID{Bytes: e.LeaseToken, Valid: e.LeaseToken != uuid.Nil}
		leases[i] = pgtype.Timestamptz{Time: e.LeaseUntil, Valid: !e.LeaseUntil.IsZero()}
		next[i] = pgtype.Timestamptz{Time: e.NextAttemptAt, Valid: !e.NextAttemptAt.IsZero()}
		codes[i] = pgtype.Text{String: e.LastErrorCode, Valid: e.LastErrorCode != ""}
		times[i] = e.UpdatedAt
	}
	const query = `
WITH updated AS (
    UPDATE public.file_cleanup_jobs job
    SET state = input.state,
        attempts = input.attempts,
        lease_token = input.token,
        lease_until = input.lease,
        next_attempt_at = input.next,
        last_error_code = input.code,
        version = input.version,
        updated_at = input.at
    FROM UNNEST(
        $1::uuid[], $2::bigint[], $3::text[], $4::integer[], $5::uuid[],
        $6::timestamptz[], $7::timestamptz[], $8::text[], $9::timestamptz[]
    ) AS input(id, version, state, attempts, token, lease, next, code, at)
    WHERE job.id = input.id AND job.version = input.version - 1
        AND job.state IN ('PENDING','RETRY') AND job.lease_token IS NULL
        AND job.not_before <= input.at AND (job.next_attempt_at IS NULL OR job.next_attempt_at <= input.at)
    RETURNING job.id
)
SELECT count(*) FROM updated
`
	var count int
	err := r.client.Executor(ctx).QueryRow(ctx, query, ids, versions, states, attempts, tokens, leases, next, codes, times).Scan(&count)
	if err != nil {
		return repository.Errors.Translate("cleanup.SaveClaims", err)
	}
	if count != len(entities) {
		return fmt.Errorf("cleanup.SaveClaims: %w", errorsdomain.ErrConflict)
	}
	return nil
}
