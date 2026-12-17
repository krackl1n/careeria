package runnerjob

import (
	"context"
	"fmt"
	"time"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/runnerjob"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) LockDue(ctx context.Context, now time.Time, limit int) ([]*domain.Job, error) {
	if err := repository.RequireTransaction(ctx, "runnerjob.LockDue"); err != nil {
		return nil, err
	}

	if now.IsZero() || limit < 1 || limit > 1000 {
		return nil, fmt.Errorf("runnerjob.LockDue: %w", repository.ErrInvalid)
	}

	const query = `
SELECT
    s.submission_id,
    s.runner_operation_id,
    s.status,
    s.attempts,
    s.next_attempt_at,
    s.lease_token,
    s.lease_until,
    s.last_error_code,
    s.version,
    s.created_at,
    s.updated_at
FROM public.runner_jobs s
WHERE s.status IN ('PENDING','RETRY') AND (s.next_attempt_at IS NULL OR s.next_attempt_at<=$1)
ORDER BY COALESCE(s.next_attempt_at,s.created_at),s.submission_id
LIMIT $2
FOR UPDATE OF s SKIP LOCKED
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, now, limit)
	if err != nil {
		return nil, repository.Errors.Translate("runnerjob.LockDue", err)
	}

	defer rows.Close()
	result := make([]*domain.Job, 0)
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return nil, repository.Errors.Translate("runnerjob.LockDue", err)
		}

		entity, err := toDomain(m)
		if err != nil {
			return nil, repository.Errors.Translate("runnerjob.LockDue", err)
		}

		result = append(result, entity)
	}

	return result, repository.Errors.Translate("runnerjob.LockDue", rows.Err())
}
