package submission

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/submission"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) Lock(ctx context.Context, sessionID, id uuid.UUID) (*domain.Submission, error) {
	if err := repository.RequireTransaction(ctx, "submission.Lock"); err != nil {
		return nil, err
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
WHERE s.session_id=$1 AND s.id=$2
FOR UPDATE OF s
`
	m, err := scan(r.client.Executor(ctx).QueryRow(ctx, query, sessionID, id))
	if err != nil {
		return nil, repository.Errors.Translate("submission.Lock", err)
	}

	entity, err := toDomain(m)
	if err != nil {
		return nil, repository.Errors.Translate("submission.Lock", err)
	}

	return entity, nil
}
