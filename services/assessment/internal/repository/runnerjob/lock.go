package runnerjob

import (
	"context"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain/runnerjob"
	"github.com/krackl1n/careeria/services/assessment/internal/repository"
)

func (r *PostgresRepository) Lock(ctx context.Context, id uuid.UUID) (*domain.Job, error) {
	if err := repository.RequireTransaction(ctx, "runnerjob.Lock"); err != nil {
		return nil, err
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
WHERE s.submission_id=$1
FOR UPDATE OF s
`
	m, err := scan(r.client.Executor(ctx).QueryRow(ctx, query, id))
	if err != nil {
		return nil, repository.Errors.Translate("runnerjob.Lock", err)
	}

	entity, err := toDomain(m)
	if err != nil {
		return nil, repository.Errors.Translate("runnerjob.Lock", err)
	}

	return entity, nil
}
