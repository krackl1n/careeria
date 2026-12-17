package submission

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) GetByOperation(ctx context.Context, operationID uuid.UUID) (*domain.Submission, error) {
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
WHERE s.runner_operation_id=$1
`
	m, err := scan(r.client.Executor(ctx).QueryRow(ctx, query, operationID))
	if err != nil {
		return nil, repository.Errors.Translate("submission.GetByOperation", err)
	}

	entity, err := toDomain(m)
	if err != nil {
		return nil, repository.Errors.Translate("submission.GetByOperation", err)
	}

	return entity, nil
}
