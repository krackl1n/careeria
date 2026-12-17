package submission

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) GetByID(ctx context.Context, sessionID, id uuid.UUID) (*domain.Submission, error) {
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
WHERE s.session_id=$1 AND s.id=$2
`
	m, err := scan(r.client.Executor(ctx).QueryRow(ctx, query, sessionID, id))
	if err != nil {
		return nil, repository.Errors.Translate("submission.GetByID", err)
	}

	entity, err := toDomain(m)
	if err != nil {
		return nil, repository.Errors.Translate("submission.GetByID", err)
	}

	return entity, nil
}
