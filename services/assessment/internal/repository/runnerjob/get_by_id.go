package runnerjob

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/runnerjob"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Job, error) {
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
WHERE s.submission_id=$1
`
	m, err := scan(r.client.Executor(ctx).QueryRow(ctx, query, id))
	if err != nil {
		return nil, repository.Errors.Translate("runnerjob.GetByID", err)
	}

	entity, err := toDomain(m)
	if err != nil {
		return nil, repository.Errors.Translate("runnerjob.GetByID", err)
	}

	return entity, nil
}
