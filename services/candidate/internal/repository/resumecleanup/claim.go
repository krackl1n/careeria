package resumecleanup

import (
	"context"
	"time"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	view "github.com/krackl1n/careeria/services/candidate/internal/readmodel"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

const claimQuery = `
WITH picked AS
    (SELECT id
     FROM public.resume_cleanup_jobs
     WHERE (status = 'PENDING'
            AND (next_attempt_at IS NULL
                 OR next_attempt_at <= $1))
         OR (status = 'PROCESSING'
             AND lease_until <= $1)
     ORDER BY created_at,
              id
     FOR UPDATE SKIP LOCKED
     LIMIT $2),
     claimed AS
    (UPDATE public.resume_cleanup_jobs j
     SET status = 'PROCESSING',
         attempts = attempts + 1,
         lease_token = gen_random_uuid(),
         lease_until = $3,
         updated_at = $1
     FROM picked p
     WHERE j.id = p.id RETURNING j.*)
SELECT j.id,
       j.resume_version_id,
       j.operation_id,
       v.operation_id,
       j.file_id,
       j.reason,
       j.status,
       j.attempts,
       j.next_attempt_at,
       j.lease_token,
       j.lease_until,
       j.last_error,
       j.created_at,
       j.updated_at
FROM claimed j
JOIN public.resume_versions v ON v.id = j.resume_version_id
ORDER BY j.created_at,
         j.id
`

func (r *PostgresRepository) Claim(ctx context.Context, limit int, now time.Time, lease time.Duration) ([]view.CleanupJob, error) {
	if limit < 1 || limit > 100 || now.IsZero() || lease <= 0 {
		return nil, domain.ErrInvalid
	}

	rows, err := r.client.Executor(ctx).Query(ctx, claimQuery, now, limit, now.Add(lease))
	if err != nil {
		return nil, pgutil.Error("claim resume cleanup", err)
	}

	defer rows.Close()
	jobs := []view.CleanupJob{}
	for rows.Next() {
		j, err := scan(rows)
		if err != nil {
			return nil, err
		}

		jobs = append(jobs, j)
	}

	return jobs, pgutil.Error("claim resume cleanup", rows.Err())
}
