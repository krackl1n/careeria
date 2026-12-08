package resumecleanup

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/krackl1n/careeria/apperr"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	cleanup "github.com/krackl1n/careeria/services/candidate/internal/domain/resumecleanup"
	"github.com/krackl1n/careeria/services/candidate/internal/repository"
	"github.com/krackl1n/careeria/txmanager"
)

func (r *PostgresRepository) LockPending(ctx context.Context, limit int, now time.Time) ([]*cleanup.Job, error) {
	if _, ok := txmanager.TxFromContext[pgx.Tx](ctx); !ok {
		return nil, fmt.Errorf("lock cleanup jobs: %w", domain.ErrTransactionRequired)
	}
	const query = `
SELECT id, version, resume_version_id, operation_id, upload_operation_id,
       file_id, reason, status, attempts, next_attempt_at, lease_token,
       lease_until, last_error, created_at, updated_at
FROM public.resume_cleanup_jobs
WHERE (status = 'PENDING' AND (next_attempt_at IS NULL OR next_attempt_at <= $1))
   OR (status = 'PROCESSING' AND lease_until <= $1)
ORDER BY created_at, id
LIMIT $2
FOR UPDATE SKIP LOCKED
`

	rows, err := r.client.Executor(ctx).Query(ctx, query, now, limit)
	if err != nil {
		return nil, repository.Errors.Translate("lock pending cleanup jobs", err)
	}
	defer rows.Close()
	jobs := []*cleanup.Job{}
	for rows.Next() {
		j, err := scan(rows)
		if err != nil {
			return nil, apperr.Wrap("resumecleanup.LockPending", err)
		}
		jobs = append(jobs, j)
	}
	return jobs, repository.Errors.Translate("lock pending cleanup jobs", rows.Err())
}
