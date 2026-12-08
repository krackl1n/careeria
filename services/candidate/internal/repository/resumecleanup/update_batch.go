package resumecleanup

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	cleanup "github.com/krackl1n/careeria/services/candidate/internal/domain/resumecleanup"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) UpdateBatch(ctx context.Context, jobs []*cleanup.Job, expected []int64) error {
	if len(jobs) != len(expected) {
		return fmt.Errorf("update cleanup batch: %w: version count differs", domain.ErrInvalid)
	}
	if len(jobs) == 0 {
		return nil
	}
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return fmt.Errorf("update cleanup batch: %w", domain.ErrTransactionRequired)
	}

	ids := make([]uuid.UUID, len(jobs))
	versions := make([]int64, len(jobs))
	files := make([]pgtype.UUID, len(jobs))
	statuses := make([]string, len(jobs))
	attempts := make([]int32, len(jobs))
	next := make([]pgtype.Timestamptz, len(jobs))
	tokens := make([]pgtype.UUID, len(jobs))
	leases := make([]pgtype.Timestamptz, len(jobs))
	reasons := make([]pgtype.Text, len(jobs))
	updated := make([]time.Time, len(jobs))
	for i, j := range jobs {
		ids[i] = j.ID
		versions[i] = j.Version
		statuses[i] = string(j.Status)
		attempts[i] = int32(j.Attempts)
		updated[i] = j.UpdatedAt
		if j.FileID != nil {
			files[i] = pgtype.UUID{
				Bytes: [16]byte(*j.FileID),
				Valid: true,
			}
		}
		if j.NextAttemptAt != nil {
			next[i] = pgtype.Timestamptz{
				Time:  *j.NextAttemptAt,
				Valid: true,
			}
		}
		if j.LeaseToken != nil {
			tokens[i] = pgtype.UUID{
				Bytes: [16]byte(*j.LeaseToken),
				Valid: true,
			}
		}
		if j.LeaseUntil != nil {
			leases[i] = pgtype.Timestamptz{
				Time:  *j.LeaseUntil,
				Valid: true,
			}
		}
		if j.LastError != nil {
			reasons[i] = pgtype.Text{
				String: *j.LastError,
				Valid:  true,
			}
		}
	}
	const query = `
UPDATE public.resume_cleanup_jobs AS j
SET version = v.version,
    file_id = v.file_id,
    status = v.status,
    attempts = v.attempts,
    next_attempt_at = v.next_at,
    lease_token = v.token,
    lease_until = v.lease_until,
    last_error = v.reason,
    updated_at = v.updated_at
FROM UNNEST(
    $1::uuid[], $2::bigint[], $3::bigint[], $4::uuid[],
    $5::text[], $6::integer[], $7::timestamptz[], $8::uuid[],
    $9::timestamptz[], $10::text[], $11::timestamptz[]
) AS v(id, expected, version, file_id, status, attempts,
       next_at, token, lease_until, reason, updated_at)
WHERE j.id = v.id
  AND j.version = v.expected
`

	tag, err := r.client.Executor(ctx).Exec(ctx, query, ids, expected, versions, files, statuses, attempts, next, tokens, leases, reasons, updated)
	if err != nil {
		return repository.Errors.Translate("update cleanup batch", err)
	}
	if tag.RowsAffected() != int64(len(jobs)) {
		return fmt.Errorf("update cleanup batch: %w", domain.ErrConflict)
	}
	return nil
}
