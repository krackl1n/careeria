package submission

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) ListLatest(ctx context.Context, sessionID uuid.UUID) ([]*domain.Submission, error) {
	const query = `
SELECT DISTINCT ON (s.task_id)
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
WHERE s.session_id=$1
ORDER BY s.task_id,s.created_at DESC,s.id DESC
`
	rows, err := r.client.Executor(ctx).Query(ctx, query, sessionID)
	if err != nil {
		return nil, repository.Errors.Translate("submission.ListLatest", err)
	}

	defer rows.Close()
	result := make([]*domain.Submission, 0)
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return nil, repository.Errors.Translate("submission.ListLatest", err)
		}

		entity, err := toDomain(m)
		if err != nil {
			return nil, repository.Errors.Translate("submission.ListLatest", err)
		}

		result = append(result, entity)
	}

	return result, repository.Errors.Translate("submission.ListLatest", rows.Err())
}
