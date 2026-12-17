package attempt

import (
	"context"
	"fmt"

	"github.com/krackl1n/careeria/postgres"
	errorsdomain "github.com/krackl1n/careeria/services/notification/internal/domain"
	domain "github.com/krackl1n/careeria/services/notification/internal/domain/attempt"
	"github.com/krackl1n/careeria/services/notification/internal/repository"
)

func (r *PostgresRepository) Update(ctx context.Context, e *domain.Attempt) error {
	if e == nil {
		return repository.ErrInvalid
	}
	const query = `
UPDATE public.delivery_attempts
SET
    status = $2,
    provider_message_id = NULLIF($3, ''),
    error_class = NULLIF($4, ''),
    finished_at = $5
WHERE id = $1
    AND job_id = $6
    AND lease_token = $7
    AND ordinal = $8
    AND status = 'STARTED'
    AND finished_at IS NULL
`
	tag, err := r.client.Executor(ctx).Exec(
		ctx,
		query,
		e.ID,
		string(e.Status),
		e.ProviderMessageID,
		e.ErrorClass,
		postgres.OptionalTime(e.FinishedAt),
		e.JobID,
		e.LeaseToken,
		e.Ordinal,
	)
	if err != nil {
		return repository.Errors.Translate("save delivery attempt", err)
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("save delivery attempt: %w", errorsdomain.ErrConflict)
	}
	return nil
}
