package runnerjob

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/runnerjob"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) LockMany(ctx context.Context, ids []uuid.UUID) ([]*domain.Job, error) {
	if err := repository.RequireTransaction(ctx, "runnerjob.LockMany"); err != nil {
		return nil, err
	}
	if len(ids) > 1000 {
		return nil, fmt.Errorf("runnerjob.LockMany: %w", repository.ErrInvalid)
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
WHERE s.submission_id=ANY($1::uuid[])
ORDER BY s.submission_id
FOR UPDATE OF s
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, ids)
	if err != nil {
		return nil, repository.Errors.Translate("runnerjob.LockMany", err)
	}
	defer rows.Close()
	result := make([]*domain.Job, 0)
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return nil, repository.Errors.Translate("runnerjob.LockMany", err)
		}
		entity, err := toDomain(m)
		if err != nil {
			return nil, repository.Errors.Translate("runnerjob.LockMany", err)
		}
		result = append(result, entity)
	}
	return result, repository.Errors.Translate("runnerjob.LockMany", rows.Err())
}
