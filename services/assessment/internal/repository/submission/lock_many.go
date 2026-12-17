package submission

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) LockMany(ctx context.Context, ids []uuid.UUID) ([]*domain.Submission, error) {
	if err := repository.RequireTransaction(ctx, "submission.LockMany"); err != nil {
		return nil, err
	}
	if len(ids) > 1000 {
		return nil, fmt.Errorf("submission.LockMany: %w", repository.ErrInvalid)
	}
	const query = `
SELECT
    s.id,
    s.revision_id,
    s.session_id,
    s.task_id,
    s.language,
    s.source_code,
    s.status,
    s.runner_operation_id,
    s.execution_time_ms,
    s.peak_memory_bytes,
    s.version,
    s.created_at,
    s.updated_at
FROM public.task_submissions s
WHERE s.id=ANY($1::uuid[])
ORDER BY s.id
FOR UPDATE OF s
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, ids)
	if err != nil {
		return nil, repository.Errors.Translate("submission.LockMany", err)
	}
	defer rows.Close()
	result := make([]*domain.Submission, 0)
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return nil, repository.Errors.Translate("submission.LockMany", err)
		}
		entity, err := toDomain(m)
		if err != nil {
			return nil, repository.Errors.Translate("submission.LockMany", err)
		}
		result = append(result, entity)
	}
	return result, repository.Errors.Translate("submission.LockMany", rows.Err())
}
