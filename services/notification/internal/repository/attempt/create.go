package attempt

import (
	"context"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain/attempt"
	"github.com/krackl1n/careeria/services/notification/internal/repository"
)

func (r *PostgresRepository) Create(ctx context.Context, e *domain.Attempt) error {
	if e == nil {
		return repository.ErrInvalid
	}
	const query = `
INSERT INTO public.delivery_attempts (
    id, job_id, ordinal, lease_token, status, started_at
)
VALUES ($1, $2, $3, $4, $5, $6)
`
	_, err := r.client.Executor(ctx).Exec(ctx, query, e.ID, e.JobID, e.Ordinal, e.LeaseToken, string(e.Status), e.StartedAt)
	return repository.Errors.Translate("create delivery attempt", err)
}
